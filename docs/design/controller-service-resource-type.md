# Design: `controller-service` as a `NifiResource` type

Status: proposed
Author: Ronald Johnson
Date: 2026-08-27

## Problem

nifikop cannot create a NiFi controller service. Every environment that needs one, and any
flow registry client backed by OAuth needs two, requires a human to build them on the canvas
by hand and copy the resulting UUIDs into configuration. That makes an operator-managed
resource depend on a manual UI step, and it makes the UUIDs per-cluster values that cannot
live in version control.

Concretely: standing up a flow registry client requires a web client service and an OAuth2
token provider, whose UUIDs become `webClientServiceId` and `oauthTokenProviderId` on the
registry client CR. Today those two values gate the whole deployment on someone opening a
browser.

## The extension point already exists

This is not a new CRD. `NifiResource` was built to grow and the intended value is already
named in the source:

- `api/v1alpha1/common_types.go` declares `ResourceControllerService ResourceType = "controller-service"`.
- The kubebuilder marker above it reads `+kubebuilder:validation:Enum={"process-group"}` and
  carries the comment `Change the list to {...,"controller-service"} when all the type are available`.
- `NifiResourceSpec.Configuration` is a `runtime.RawExtension` unmarshalled to a generic map,
  so a property map needs no schema change.
- `internal/controller/nifiresource_controller.go` dispatches on type at exactly four points:
  `existResource`, `createResource`, `syncResource`, `removeResource`.

So the work is finishing a planned type, not proposing a new one.

## Scope

### In scope

Create, read, update, delete and enable a controller service at either controller scope or
process-group scope, driven declaratively from a `NifiResource`.

### Deliberately out of scope for the first pass

- **Dependency ordering between controller services.** A service that references another
  will fail to enable until its dependency is enabled. Reconcile retry handles the small
  cases. A real dependency graph is a separate change.
- **Disable-and-drain of referenced components.** Disabling a service that running
  processors reference requires stopping them first. That is a wider blast radius than
  `updateStrategy: drain` on a dataflow and is not needed to stand up a registry client.
  The first pass fails loudly rather than cascading.

## Proposed spec

```yaml
apiVersion: nifi.konpyutaika.com/v1alpha1
kind: NifiResource
metadata:
  name: ado-oauth2-token-provider
  namespace: nifi
spec:
  type: controller-service
  displayName: ado-oauth2-token-provider
  clusterRef:
    name: revhub-nifi
    namespace: nifi
  configuration:
    # Required. The controller service implementation class.
    type: org.apache.nifi.oauth2.StandardOauth2AccessTokenProvider
    # Optional. Pins the NAR. Defaults to whatever NiFi resolves for the class.
    bundle:
      group: org.apache.nifi
      artifact: nifi-oauth2-provider-nar
      version: 2.5.0
    # Optional. Desired run state. ENABLED or DISABLED, default ENABLED.
    state: ENABLED
    comments: "Managed by nifikop"
    properties:
      "Authorization Server URL": https://login.microsoftonline.com/.../oauth2/v2.0/token
      "Grant Type": client_credentials
```

### Scope selection

Controller scope is the default, because it is what registry clients require and what the
existing `parentProcessGroupID` fallback cannot express.

- No `parentProcessGroupID` and no `parentProcessGroupRef` set: **controller scope**, via
  `ControllerApi.CreateControllerService`.
- Either parent field set: **process-group scope**, via
  `ProcessGroupsApi.CreateControllerService1`.

Note this deliberately reads the spec fields directly rather than calling
`GetParentProcessGroupID`, which falls back to the root process group id. Creating a service
at the root process group is not the same thing as creating it at controller level, and
conflating them would silently produce a service a registry client cannot reference.

### Sensitive properties

An OAuth token provider holds a client secret. Sensitive values must not sit in
`configuration.properties` in plaintext. This needs the same `secretRefs` treatment
`NifiParameterContext` has.

Carry forward the known sharp edge: `NifiParameterContext.spec.secretRefs` is only
`{name, namespace}` with no key mapping, so nifikop names each parameter after the Secret
key. Any `secretRefs` added here should either adopt an explicit key-to-property mapping
from the start or document the same naming rule loudly. Adding the field without a mapping
repeats a bug we have already paid for.

## Implementation plan

| Layer | File | Status |
| --- | --- | --- |
| Client CRUD | `pkg/nificlient/controllerservice.go` | **done, tested** |
| Client interface | `pkg/nificlient/client.go` | **done** |
| Client tests | `pkg/nificlient/controllerservice_test.go` | **done, 6 passing** |
| Type enum | `api/v1alpha1/common_types.go` | pending |
| Type helper | `api/v1alpha1/nifiresource_types.go`, `IsControllerService()` | pending |
| CRD regen | `config/crd/bases/`, `helm/nifikop/crds/` | pending |
| Wrapper | `pkg/clientwrappers/controllerservice/controllerservice.go` | pending |
| Dispatch | `internal/controller/nifiresource_controller.go` | pending |
| Sample + docs | `config/samples/`, `site/docs/` | pending |

The enum flip is deliberately held back until the wrapper and dispatch land. Widening the
enum first would let a user create a `type: controller-service` resource that the reconciler
silently ignores, which is worse than rejecting it.

### State machine

NiFi requires a controller service to be `DISABLED` before it can be updated or removed, and
`ENABLED` to be usable. The wrapper therefore needs:

- `Create`: create (lands `DISABLED`), then enable if `configuration.state` is `ENABLED`.
- `Sync`: if properties drift, disable, update, re-enable. If only `state` drifts, just
  change run status.
- `Remove`: disable, then delete with the current revision version.

Enabling is asynchronous. `UpdateRunStatus2` returns before the service reaches `ENABLED`,
and it can settle in `ENABLING` or fail validation. `Sync` must treat "not yet enabled" as
requeue rather than error, in the same shape as
`errorfactory.NifiParentProcessGroupSyncing{}` in `processgroup.go`.

## Validation status

`pkg/nificlient` changes build clean, `go vet` clean, and the six new tests pass. The tests
register `httpmock` responders on exact URLs, so they confirm the REST paths:

- `GET  /controller-services/{id}`
- `POST /controller/controller-services`
- `POST /process-groups/{pgId}/controller-services`
- `PUT  /controller-services/{id}`
- `PUT  /controller-services/{id}/run-status`
- `DELETE /controller-services/{id}`

The full `./pkg/... ./api/...` suite is green.

**Not yet validated against a live NiFi cluster.** The enable/disable timing behaviour in
particular is described from the API contract, not observed.

## Upstream

Same path as the `azuredevops` flow registry client type: land on the fork, roll the image,
then upstream. Worth opening the upstream issue first to check whether the maintainers have
a different shape in mind for `configuration`, since that choice is hard to change later.
