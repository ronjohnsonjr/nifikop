package controllerservice

import (
	v1alpha1 "github.com/konpyutaika/nifikop/api/v1alpha1"
	nigoapi "github.com/konpyutaika/nigoapi/pkg/nifi"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	runtime "k8s.io/apimachinery/pkg/runtime"
	"testing"
)

func controllerServiceResource(configuration string) *v1alpha1.NifiResource {
	return &v1alpha1.NifiResource{
		ObjectMeta: metav1.ObjectMeta{Name: "ado-oauth2-token-provider"},
		Spec: v1alpha1.NifiResourceSpec{
			Type:          v1alpha1.ResourceControllerService,
			Configuration: runtime.RawExtension{Raw: []byte(configuration)},
		},
	}
}

func TestGetControllerServiceConfigurationDefaultsState(t *testing.T) {
	resource := controllerServiceResource(`{"type":"org.apache.nifi.Mock","properties":{"Enabled":true}}`)

	configuration, err := getControllerServiceConfiguration(resource)
	if err != nil {
		t.Fatalf("getControllerServiceConfiguration() error = %v", err)
	}

	if configuration.State != stateEnabled {
		t.Fatalf("default state = %q, want %q", configuration.State, stateEnabled)
	}
	if configuration.Properties["Enabled"] != true {
		t.Fatalf("property value = %#v, want true", configuration.Properties["Enabled"])
	}
}

func TestUpdateControllerServiceEntity(t *testing.T) {
	resource := controllerServiceResource(`{
  "type":"org.apache.nifi.Mock",
  "bundle":{"group":"org.apache.nifi","artifact":"nifi-mock-nar","version":"2.5.0"},
  "comments":"managed",
  "properties":{"Property":"value"}
}`)
	entity := &nigoapi.ControllerServiceEntity{}

	if err := updateControllerServiceEntity(resource, entity); err != nil {
		t.Fatalf("updateControllerServiceEntity() error = %v", err)
	}

	if entity.Revision == nil || entity.Revision.Version == nil || *entity.Revision.Version != 0 {
		t.Fatalf("entity revision was not initialized: %#v", entity.Revision)
	}
	if entity.Component == nil {
		t.Fatal("entity component was not initialized")
	}
	if entity.Component.Name != resource.Name || entity.Component.Type_ != "org.apache.nifi.Mock" {
		t.Fatalf("entity identity = %#v", entity.Component)
	}
	if entity.Component.State != stateDisabled {
		t.Fatalf("entity state = %q, want %q", entity.Component.State, stateDisabled)
	}
	if entity.Component.Properties["Property"] != "value" {
		t.Fatalf("entity properties = %#v", entity.Component.Properties)
	}
	if entity.Component.Bundle == nil || entity.Component.Bundle.Artifact != "nifi-mock-nar" {
		t.Fatalf("entity bundle = %#v", entity.Component.Bundle)
	}
}

func TestControllerServiceIsSyncIgnoresDesiredState(t *testing.T) {
	resource := controllerServiceResource(`{
  "type":"org.apache.nifi.Mock",
  "state":"ENABLED",
  "comments":"managed",
  "properties":{"Property":"value"}
}`)
	entity := &nigoapi.ControllerServiceEntity{
		Component: &nigoapi.ControllerServiceDto{
			Name:       resource.Name,
			Type_:      "org.apache.nifi.Mock",
			State:      stateDisabled,
			Comments:   "managed",
			Properties: map[string]string{"Property": "value"},
		},
	}

	isSync, err := controllerServiceIsSync(resource, entity)
	if err != nil {
		t.Fatalf("controllerServiceIsSync() error = %v", err)
	}
	if !isSync {
		t.Fatal("controller service configuration should be in sync")
	}
}

func TestControllerServiceStateUsesStatusFallback(t *testing.T) {
	entity := &nigoapi.ControllerServiceEntity{
		Status: &nigoapi.ControllerServiceStatusDto{RunStatus: stateEnabled},
	}

	if state := controllerServiceState(entity); state != stateEnabled {
		t.Fatalf("controllerServiceState() = %q, want %q", state, stateEnabled)
	}
}

func TestGetControllerServiceConfigurationRejectsInvalidState(t *testing.T) {
	resource := controllerServiceResource(`{"type":"org.apache.nifi.Mock","state":"RUNNING"}`)

	if _, err := getControllerServiceConfiguration(resource); err == nil {
		t.Fatal("getControllerServiceConfiguration() error = nil, want invalid state error")
	}
}
