package nificlient

import (
	"strconv"

	"github.com/antihax/optional"
	nigoapi "github.com/konpyutaika/nigoapi/pkg/nifi"
	"go.uber.org/zap"
)

func (n *nifiClient) GetControllerService(id string) (*nigoapi.ControllerServiceEntity, error) {
	// Get nigoapi client, favoring the one associated to the coordinator node.
	client, context := n.privilegeCoordinatorClient()
	if client == nil {
		n.log.Error("Error during creating node client", zap.Error(ErrNoNodeClientsAvailable))
		return nil, ErrNoNodeClientsAvailable
	}

	// Request on Nifi Rest API to get the controller service informations
	csEntity, rsp, body, err := client.ControllerServicesApi.GetControllerService(context, id, nil)
	if rsp != nil {
		defer rsp.Body.Close()
	}

	if err := errorGetOperation(rsp, body, err, n.log); err != nil {
		return nil, err
	}

	return &csEntity, nil
}

// CreateControllerService creates a controller-level (management) controller
// service, the scope required by flow registry clients.
func (n *nifiClient) CreateControllerService(entity nigoapi.ControllerServiceEntity) (*nigoapi.ControllerServiceEntity, error) {
	// Get nigoapi client, favoring the one associated to the coordinator node.
	client, context := n.privilegeCoordinatorClient()
	if client == nil {
		n.log.Error("Error during creating node client", zap.Error(ErrNoNodeClientsAvailable))
		return nil, ErrNoNodeClientsAvailable
	}

	// Request on Nifi Rest API to create the controller service
	csEntity, rsp, body, err := client.ControllerApi.CreateControllerService(context, entity)
	if rsp != nil {
		defer rsp.Body.Close()
	}
	if err := errorCreateOperation(rsp, body, err, n.log); err != nil {
		return nil, err
	}

	return &csEntity, nil
}

// CreateProcessGroupControllerService creates a controller service scoped to a
// process group rather than to the controller.
func (n *nifiClient) CreateProcessGroupControllerService(entity nigoapi.ControllerServiceEntity,
	pgId string,
) (*nigoapi.ControllerServiceEntity, error) {
	// Get nigoapi client, favoring the one associated to the coordinator node.
	client, context := n.privilegeCoordinatorClient()
	if client == nil {
		n.log.Error("Error during creating node client", zap.Error(ErrNoNodeClientsAvailable))
		return nil, ErrNoNodeClientsAvailable
	}

	// Request on Nifi Rest API to create the controller service in the process group
	csEntity, rsp, body, err := client.ProcessGroupsApi.CreateControllerService1(context, entity, pgId)
	if rsp != nil {
		defer rsp.Body.Close()
	}
	if err := errorCreateOperation(rsp, body, err, n.log); err != nil {
		return nil, err
	}

	return &csEntity, nil
}

func (n *nifiClient) UpdateControllerService(entity nigoapi.ControllerServiceEntity) (*nigoapi.ControllerServiceEntity, error) {
	// Get nigoapi client, favoring the one associated to the coordinator node.
	client, context := n.privilegeCoordinatorClient()
	if client == nil {
		n.log.Error("Error during creating node client", zap.Error(ErrNoNodeClientsAvailable))
		return nil, ErrNoNodeClientsAvailable
	}

	// Request on Nifi Rest API to update the controller service
	csEntity, rsp, body, err := client.ControllerServicesApi.UpdateControllerService(context, entity, entity.Id)
	if rsp != nil {
		defer rsp.Body.Close()
	}
	if err := errorUpdateOperation(rsp, body, err, n.log); err != nil {
		return nil, err
	}

	return &csEntity, nil
}

// UpdateControllerServiceRunStatus moves a controller service between ENABLED
// and DISABLED. A service must be DISABLED before it can be updated or removed.
func (n *nifiClient) UpdateControllerServiceRunStatus(id string,
	entity nigoapi.ControllerServiceRunStatusEntity,
) (*nigoapi.ControllerServiceEntity, error) {
	// Get nigoapi client, favoring the one associated to the coordinator node.
	client, context := n.privilegeCoordinatorClient()
	if client == nil {
		n.log.Error("Error during creating node client", zap.Error(ErrNoNodeClientsAvailable))
		return nil, ErrNoNodeClientsAvailable
	}

	// Request on Nifi Rest API to update the controller service run status
	csEntity, rsp, body, err := client.ControllerServicesApi.UpdateRunStatus2(context, entity, id)
	if rsp != nil {
		defer rsp.Body.Close()
	}
	if err := errorUpdateOperation(rsp, body, err, n.log); err != nil {
		return nil, err
	}

	return &csEntity, nil
}

func (n *nifiClient) RemoveControllerService(entity nigoapi.ControllerServiceEntity) error {
	// Get nigoapi client, favoring the one associated to the coordinator node.
	client, context := n.privilegeCoordinatorClient()
	if client == nil {
		n.log.Error("Error during creating node client", zap.Error(ErrNoNodeClientsAvailable))
		return ErrNoNodeClientsAvailable
	}

	// Request on Nifi Rest API to remove the controller service
	_, rsp, body, err := client.ControllerServicesApi.RemoveControllerService(context, entity.Id,
		&nigoapi.ControllerServicesApiRemoveControllerServiceOpts{
			Version: optional.NewInterface(strconv.FormatInt(*entity.Revision.Version, 10)),
		})
	if rsp != nil {
		defer rsp.Body.Close()
	}

	return errorDeleteOperation(rsp, body, err, n.log)
}
