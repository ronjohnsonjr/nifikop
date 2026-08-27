package nificlient

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/jarcoal/httpmock"
	nigoapi "github.com/konpyutaika/nigoapi/pkg/nifi"
	"github.com/stretchr/testify/assert"
)

const csId = "16cfd2ec-0174-1000-0000-00004b9b35cc"

func MockControllerServiceEntity(id, name, csType, state string) nigoapi.ControllerServiceEntity {
	var version int64 = 10
	return nigoapi.ControllerServiceEntity{
		Id:       id,
		Revision: &nigoapi.RevisionDto{Version: &version},
		Component: &nigoapi.ControllerServiceDto{
			Id:    id,
			Name:  name,
			Type_: csType,
			State: state,
		},
	}
}

func TestGetControllerService(t *testing.T) {
	assert := assert.New(t)

	entity, err := testGetControllerService(t, csId, 200)
	assert.Nil(err)
	assert.NotNil(entity)

	entity, err = testGetControllerService(t, csId, 404)
	assert.IsType(ErrNifiClusterReturned404, err)
	assert.Nil(entity)

	entity, err = testGetControllerService(t, csId, 500)
	assert.IsType(ErrNifiClusterNotReturned200, err)
	assert.Nil(entity)
}

func testGetControllerService(t *testing.T, id string, status int) (*nigoapi.ControllerServiceEntity, error) {
	cluster := testClusterMock(t)

	client, err := testClientFromCluster(cluster, false)
	if err != nil {
		return nil, err
	}

	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	url := nifiAddress(cluster, fmt.Sprintf("/controller-services/%s", id))
	httpmock.RegisterResponder(http.MethodGet, url,
		func(req *http.Request) (*http.Response, error) {
			return httpmock.NewJsonResponse(
				status,
				MockControllerServiceEntity(id, "cs-mock", "org.apache.nifi.Mock", "ENABLED"))
		})

	return client.GetControllerService(id)
}

func TestCreateControllerService(t *testing.T) {
	assert := assert.New(t)

	mockEntity := MockControllerServiceEntity(csId, "cs-mock", "org.apache.nifi.Mock", "DISABLED")

	entity, err := testCreateControllerService(t, &mockEntity, 201)
	assert.Nil(err)
	assert.NotNil(entity)

	entity, err = testCreateControllerService(t, &mockEntity, 404)
	assert.IsType(ErrNifiClusterReturned404, err)
	assert.Nil(entity)

	entity, err = testCreateControllerService(t, &mockEntity, 500)
	assert.IsType(ErrNifiClusterNotReturned200, err)
	assert.Nil(entity)
}

func testCreateControllerService(t *testing.T, entity *nigoapi.ControllerServiceEntity, status int) (*nigoapi.ControllerServiceEntity, error) {
	cluster := testClusterMock(t)

	client, err := testClientFromCluster(cluster, false)
	if err != nil {
		return nil, err
	}

	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	url := nifiAddress(cluster, "/controller/controller-services")
	httpmock.RegisterResponder(http.MethodPost, url,
		func(req *http.Request) (*http.Response, error) {
			return httpmock.NewJsonResponse(status, entity)
		})

	return client.CreateControllerService(*entity)
}

func TestCreateProcessGroupControllerService(t *testing.T) {
	assert := assert.New(t)

	pgId := "16cfd2ec-0174-1000-0000-00004b9b35bb"
	mockEntity := MockControllerServiceEntity(csId, "cs-mock", "org.apache.nifi.Mock", "DISABLED")

	entity, err := testCreateProcessGroupControllerService(t, &mockEntity, pgId, 201)
	assert.Nil(err)
	assert.NotNil(entity)

	entity, err = testCreateProcessGroupControllerService(t, &mockEntity, pgId, 404)
	assert.IsType(ErrNifiClusterReturned404, err)
	assert.Nil(entity)

	entity, err = testCreateProcessGroupControllerService(t, &mockEntity, pgId, 500)
	assert.IsType(ErrNifiClusterNotReturned200, err)
	assert.Nil(entity)
}

func testCreateProcessGroupControllerService(t *testing.T, entity *nigoapi.ControllerServiceEntity,
	pgId string, status int,
) (*nigoapi.ControllerServiceEntity, error) {
	cluster := testClusterMock(t)

	client, err := testClientFromCluster(cluster, false)
	if err != nil {
		return nil, err
	}

	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	url := nifiAddress(cluster, fmt.Sprintf("/process-groups/%s/controller-services", pgId))
	httpmock.RegisterResponder(http.MethodPost, url,
		func(req *http.Request) (*http.Response, error) {
			return httpmock.NewJsonResponse(status, entity)
		})

	return client.CreateProcessGroupControllerService(*entity, pgId)
}

func TestUpdateControllerService(t *testing.T) {
	assert := assert.New(t)

	mockEntity := MockControllerServiceEntity(csId, "cs-mock", "org.apache.nifi.Mock", "DISABLED")

	entity, err := testUpdateControllerService(t, &mockEntity, 200)
	assert.Nil(err)
	assert.NotNil(entity)

	entity, err = testUpdateControllerService(t, &mockEntity, 404)
	assert.IsType(ErrNifiClusterReturned404, err)
	assert.Nil(entity)

	entity, err = testUpdateControllerService(t, &mockEntity, 500)
	assert.IsType(ErrNifiClusterNotReturned200, err)
	assert.Nil(entity)
}

func testUpdateControllerService(t *testing.T, entity *nigoapi.ControllerServiceEntity, status int) (*nigoapi.ControllerServiceEntity, error) {
	cluster := testClusterMock(t)

	client, err := testClientFromCluster(cluster, false)
	if err != nil {
		return nil, err
	}

	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	url := nifiAddress(cluster, fmt.Sprintf("/controller-services/%s", entity.Id))
	httpmock.RegisterResponder(http.MethodPut, url,
		func(req *http.Request) (*http.Response, error) {
			return httpmock.NewJsonResponse(status, entity)
		})

	return client.UpdateControllerService(*entity)
}

func TestUpdateControllerServiceRunStatus(t *testing.T) {
	assert := assert.New(t)

	entity, err := testUpdateControllerServiceRunStatus(t, csId, "ENABLED", 200)
	assert.Nil(err)
	assert.NotNil(entity)

	entity, err = testUpdateControllerServiceRunStatus(t, csId, "ENABLED", 404)
	assert.IsType(ErrNifiClusterReturned404, err)
	assert.Nil(entity)

	entity, err = testUpdateControllerServiceRunStatus(t, csId, "ENABLED", 500)
	assert.IsType(ErrNifiClusterNotReturned200, err)
	assert.Nil(entity)
}

func testUpdateControllerServiceRunStatus(t *testing.T, id, state string, status int) (*nigoapi.ControllerServiceEntity, error) {
	cluster := testClusterMock(t)

	client, err := testClientFromCluster(cluster, false)
	if err != nil {
		return nil, err
	}

	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	var version int64 = 10
	runStatus := nigoapi.ControllerServiceRunStatusEntity{
		Revision: &nigoapi.RevisionDto{Version: &version},
		State:    state,
	}

	url := nifiAddress(cluster, fmt.Sprintf("/controller-services/%s/run-status", id))
	httpmock.RegisterResponder(http.MethodPut, url,
		func(req *http.Request) (*http.Response, error) {
			return httpmock.NewJsonResponse(
				status,
				MockControllerServiceEntity(id, "cs-mock", "org.apache.nifi.Mock", state))
		})

	return client.UpdateControllerServiceRunStatus(id, runStatus)
}

func TestRemoveControllerService(t *testing.T) {
	assert := assert.New(t)

	mockEntity := MockControllerServiceEntity(csId, "cs-mock", "org.apache.nifi.Mock", "DISABLED")

	err := testRemoveControllerService(t, &mockEntity, 200)
	assert.Nil(err)

	err = testRemoveControllerService(t, &mockEntity, 404)
	assert.Nil(err)

	err = testRemoveControllerService(t, &mockEntity, 500)
	assert.IsType(ErrNifiClusterNotReturned200, err)
}

func testRemoveControllerService(t *testing.T, entity *nigoapi.ControllerServiceEntity, status int) error {
	cluster := testClusterMock(t)

	client, err := testClientFromCluster(cluster, false)
	if err != nil {
		return err
	}

	httpmock.Activate()
	defer httpmock.DeactivateAndReset()

	url := nifiAddress(cluster, fmt.Sprintf("/controller-services/%s", entity.Id))
	httpmock.RegisterResponder(http.MethodDelete, url,
		func(req *http.Request) (*http.Response, error) {
			return httpmock.NewJsonResponse(status, entity)
		})

	return client.RemoveControllerService(*entity)
}
