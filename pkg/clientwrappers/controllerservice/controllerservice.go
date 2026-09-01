package controllerservice

import (
	"encoding/json"
	"errors"
	"fmt"
	v1alpha1 "github.com/konpyutaika/nifikop/api/v1alpha1"
	"github.com/konpyutaika/nifikop/pkg/clientwrappers"
	"github.com/konpyutaika/nifikop/pkg/common"
	"github.com/konpyutaika/nifikop/pkg/errorfactory"
	"github.com/konpyutaika/nifikop/pkg/nificlient"
	"github.com/konpyutaika/nifikop/pkg/util/clientconfig"
	nigoapi "github.com/konpyutaika/nigoapi/pkg/nifi"
	"reflect"
	"strings"
)

const (
	stateEnabled  = "ENABLED"
	stateDisabled = "DISABLED"
)

var log = common.CustomLogger().Named("controllerservice-method")

type controllerServiceConfiguration struct {
	Type       string                 `json:"type"`
	Bundle     *nigoapi.BundleDto     `json:"bundle,omitempty"`
	State      string                 `json:"state,omitempty"`
	Comments   string                 `json:"comments,omitempty"`
	Properties map[string]interface{} `json:"properties,omitempty"`
}

func ExistControllerService(resource *v1alpha1.NifiResource, config *clientconfig.NifiConfig) (bool, error) {
	if resource.Status.Id == "" {
		return false, nil
	}

	nClient, err := common.NewClusterConnection(log, config)
	if err != nil {
		return false, err
	}

	entity, err := nClient.GetControllerService(resource.Status.Id)
	if err := clientwrappers.ErrorGetOperation(log, err, "Get controller-service"); err != nil {
		if errors.Is(err, nificlient.ErrNifiClusterReturned404) {
			return false, nil
		}
		return false, err
	}

	return entity != nil, nil
}

func CreateControllerService(resource *v1alpha1.NifiResource,
	config *clientconfig.NifiConfig, parentProcessGroupID string) (*v1alpha1.NifiResourceStatus, error) {
	serviceConfig, err := getControllerServiceConfiguration(resource)
	if err != nil {
		return nil, err
	}

	nClient, err := common.NewClusterConnection(log, config)
	if err != nil {
		return nil, err
	}

	entity := &nigoapi.ControllerServiceEntity{}
	if err := updateControllerServiceEntity(resource, entity); err != nil {
		return nil, err
	}

	parentID := controllerServiceParentID(resource, parentProcessGroupID)
	if parentID == "" {
		entity, err = nClient.CreateControllerService(*entity)
	} else {
		entity, err = nClient.CreateProcessGroupControllerService(*entity, parentID)
	}
	if err := clientwrappers.ErrorCreateOperation(log, err, "Create controller-service "+resource.Name); err != nil {
		return nil, err
	}

	if serviceConfig.State == stateEnabled {
		entity, err = updateControllerServiceState(nClient, entity, stateEnabled)
		if err != nil {
			return nil, err
		}
	}

	return controllerServiceStatus(entity), nil
}

func SyncControllerService(resource *v1alpha1.NifiResource,
	config *clientconfig.NifiConfig, parentProcessGroupID string) (*v1alpha1.NifiResourceStatus, error) {
	serviceConfig, err := getControllerServiceConfiguration(resource)
	if err != nil {
		return nil, err
	}

	nClient, err := common.NewClusterConnection(log, config)
	if err != nil {
		return nil, err
	}

	entity, err := nClient.GetControllerService(resource.Status.Id)
	if err := clientwrappers.ErrorGetOperation(log, err, "Get controller-service"); err != nil {
		return nil, err
	}

	state := controllerServiceState(entity)
	if state == "" {
		return nil, fmt.Errorf("controller-service %s has no run state", resource.Name)
	}
	if state == "INVALID" {
		return nil, controllerServiceInvalidError(entity)
	}
	if isControllerServiceStateChanging(state) {
		return controllerServiceStatus(entity), errorfactory.NifiControllerServiceScheduling{}
	}

	isSync, err := controllerServiceIsSync(resource, entity)
	if err != nil {
		return nil, err
	}

	if !isSync && state != stateDisabled {
		entity, err = updateControllerServiceState(nClient, entity, stateDisabled)
		if err != nil {
			return nil, err
		}
		state = controllerServiceState(entity)
		if state != stateDisabled {
			return controllerServiceStatus(entity), errorfactory.NifiControllerServiceScheduling{}
		}
	}

	if !isSync {
		if err := updateControllerServiceEntity(resource, entity); err != nil {
			return nil, err
		}
		entity, err = nClient.UpdateControllerService(*entity)
		if err := clientwrappers.ErrorUpdateOperation(log, err, "Update controller-service "+resource.Name); err != nil {
			return nil, err
		}
		state = stateDisabled
	}

	if serviceConfig.State != state {
		entity, err = updateControllerServiceState(nClient, entity, serviceConfig.State)
		if err != nil {
			return nil, err
		}
		if controllerServiceState(entity) != serviceConfig.State {
			return controllerServiceStatus(entity), errorfactory.NifiControllerServiceScheduling{}
		}
	}

	return controllerServiceStatus(entity), nil
}

func RemoveControllerService(resource *v1alpha1.NifiResource, config *clientconfig.NifiConfig) error {
	nClient, err := common.NewClusterConnection(log, config)
	if err != nil {
		return err
	}

	entity, err := nClient.GetControllerService(resource.Status.Id)
	if err := clientwrappers.ErrorGetOperation(log, err, "Get controller-service for removal"); err != nil {
		if errors.Is(err, nificlient.ErrNifiClusterReturned404) {
			return nil
		}
		return err
	}

	state := controllerServiceState(entity)
	if state == "" {
		return fmt.Errorf("controller-service %s has no run state", resource.Name)
	}
	if isControllerServiceStateChanging(state) {
		return errorfactory.NifiControllerServiceScheduling{}
	}
	if state != stateDisabled {
		entity, err = updateControllerServiceState(nClient, entity, stateDisabled)
		if err != nil {
			return err
		}
		if controllerServiceState(entity) != stateDisabled {
			return errorfactory.NifiControllerServiceScheduling{}
		}
	}

	err = nClient.RemoveControllerService(*entity)
	return clientwrappers.ErrorRemoveOperation(log, err, "Remove controller-service "+resource.Name)
}

func getControllerServiceConfiguration(resource *v1alpha1.NifiResource) (*controllerServiceConfiguration, error) {
	rawConfiguration, err := resource.Spec.GetConfiguration()
	if err != nil {
		return nil, fmt.Errorf("read controller-service configuration: %w", err)
	}

	encodedConfiguration, err := json.Marshal(rawConfiguration)
	if err != nil {
		return nil, fmt.Errorf("encode controller-service configuration: %w", err)
	}

	configuration := &controllerServiceConfiguration{}
	if err := json.Unmarshal(encodedConfiguration, configuration); err != nil {
		return nil, fmt.Errorf("decode controller-service configuration: %w", err)
	}
	if configuration.Type == "" {
		return nil, fmt.Errorf("controller-service %s requires configuration.type", resource.Name)
	}
	if configuration.State == "" {
		configuration.State = stateEnabled
	}
	if configuration.State != stateEnabled && configuration.State != stateDisabled {
		return nil, fmt.Errorf("controller-service %s has unsupported configuration.state %q", resource.Name, configuration.State)
	}

	return configuration, nil
}

func controllerServiceParentID(resource *v1alpha1.NifiResource, resolvedParentID string) string {
	if resolvedParentID != "" {
		return resolvedParentID
	}
	return resource.Spec.ParentProcessGroupID
}

func updateControllerServiceEntity(resource *v1alpha1.NifiResource, entity *nigoapi.ControllerServiceEntity) error {
	configuration, err := getControllerServiceConfiguration(resource)
	if err != nil {
		return err
	}

	if entity.Revision == nil || entity.Revision.Version == nil {
		version := int64(0)
		entity.Revision = &nigoapi.RevisionDto{Version: &version}
	}
	if entity.Component == nil {
		entity.Component = &nigoapi.ControllerServiceDto{}
	}

	entity.Component.Name = resource.GetDisplayName()
	entity.Component.Type_ = configuration.Type
	entity.Component.Comments = configuration.Comments
	entity.Component.Properties = stringProperties(configuration.Properties)
	entity.Component.State = stateDisabled
	if configuration.Bundle != nil {
		entity.Component.Bundle = configuration.Bundle
	}

	return nil
}

func stringProperties(properties map[string]interface{}) map[string]string {
	result := make(map[string]string, len(properties))
	for key, value := range properties {
		if stringValue, ok := value.(string); ok {
			result[key] = stringValue
			continue
		}
		result[key] = fmt.Sprint(value)
	}
	return result
}

func controllerServiceIsSync(resource *v1alpha1.NifiResource, entity *nigoapi.ControllerServiceEntity) (bool, error) {
	configuration, err := getControllerServiceConfiguration(resource)
	if err != nil {
		return false, err
	}
	if entity == nil || entity.Component == nil {
		return false, nil
	}

	return resource.GetDisplayName() == entity.Component.Name &&
		configuration.Type == entity.Component.Type_ &&
		configuration.Comments == entity.Component.Comments &&
		reflect.DeepEqual(stringProperties(configuration.Properties), entity.Component.Properties) &&
		(configuration.Bundle == nil || reflect.DeepEqual(configuration.Bundle, entity.Component.Bundle)), nil
}

func controllerServiceState(entity *nigoapi.ControllerServiceEntity) string {
	if entity == nil {
		return ""
	}
	if entity.Component != nil && entity.Component.State != "" {
		return entity.Component.State
	}
	if entity.Status != nil {
		return entity.Status.RunStatus
	}
	return ""
}

func isControllerServiceStateChanging(state string) bool {
	return state == "ENABLING" || state == "DISABLING"
}

func controllerServiceInvalidError(entity *nigoapi.ControllerServiceEntity) error {
	if entity != nil && entity.Component != nil && len(entity.Component.ValidationErrors) > 0 {
		return fmt.Errorf("controller-service %s is invalid: %s", entity.Component.Name, strings.Join(entity.Component.ValidationErrors, "; "))
	}
	return fmt.Errorf("controller-service is invalid")
}

func updateControllerServiceState(nClient nificlient.NifiClient,
	entity *nigoapi.ControllerServiceEntity, state string) (*nigoapi.ControllerServiceEntity, error) {
	updatedEntity, err := nClient.UpdateControllerServiceRunStatus(entity.Id, nigoapi.ControllerServiceRunStatusEntity{
		Revision: entity.Revision,
		State:    state,
	})
	if err := clientwrappers.ErrorUpdateOperation(log, err, "Update controller-service run status"); err != nil {
		return nil, err
	}
	return updatedEntity, nil
}

func controllerServiceStatus(entity *nigoapi.ControllerServiceEntity) *v1alpha1.NifiResourceStatus {
	status := &v1alpha1.NifiResourceStatus{}
	if entity == nil {
		return status
	}
	status.Id = entity.Id
	if entity.Revision != nil && entity.Revision.Version != nil {
		status.Version = *entity.Revision.Version
	}
	return status
}
