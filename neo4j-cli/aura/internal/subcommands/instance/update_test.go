// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

package instance_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/neo4j/cli/neo4j-cli/aura/internal/test/testutils"
)

func TestUpdateMemory(t *testing.T) {
	helper := testutils.NewAuraTestHelper(t)
	defer helper.Close()

	instanceId := "2f49c2b3"

	mockHandler := helper.NewRequestHandlerMock(fmt.Sprintf("/v1/instances/%s", instanceId), http.StatusAccepted, `{
		"data": {
			"id": "2f49c2b3",
			"name": "Production",
			"status": "updating",
			"connection_url": "YOUR_CONNECTION_URL",
			"tenant_id": "YOUR_TENANT_ID",
			"cloud_provider": "gcp",
			"memory": "8GB",
			"region": "europe-west1",
			"type": "enterprise-db"
		}
	}`)

	helper.ExecuteCommand(fmt.Sprintf("instance update %s --memory 8GB", instanceId))

	mockHandler.AssertCalledTimes(1)
	mockHandler.AssertCalledWithMethod(http.MethodPatch)
	mockHandler.AssertCalledWithBody(`{"memory":"8GB"}`)

	helper.AssertOutJson(`{
	  "data": {
		"cloud_provider": "gcp",
		"connection_url": "YOUR_CONNECTION_URL",
		"id": "2f49c2b3",
		"memory": "8GB",
		"name": "Production",
		"region": "europe-west1",
		"status": "updating",
		"tenant_id": "YOUR_TENANT_ID",
		"type": "enterprise-db"
	  }
	}`)
}

func TestUpdateName(t *testing.T) {
	helper := testutils.NewAuraTestHelper(t)
	defer helper.Close()

	instanceId := "2f49c2b3"

	mockHandler := helper.NewRequestHandlerMock(fmt.Sprintf("/v1/instances/%s", instanceId), http.StatusOK, `{
		"data": {
			"id": "2f49c2b3",
			"name": "New Name",
			"status": "updating",
			"connection_url": "YOUR_CONNECTION_URL",
			"tenant_id": "YOUR_TENANT_ID",
			"cloud_provider": "gcp",
			"memory": "4GB",
			"region": "europe-west1",
			"type": "enterprise-db"
		}
	}`)

	helper.ExecuteCommand(fmt.Sprintf(`instance update %s --name "New Name"`, instanceId))

	mockHandler.AssertCalledTimes(1)
	mockHandler.AssertCalledWithMethod(http.MethodPatch)
	mockHandler.AssertCalledWithBody(`{"name":"New Name"}`)

	helper.AssertOutJson(`{
	  "data": {
		"cloud_provider": "gcp",
		"connection_url": "YOUR_CONNECTION_URL",
		"id": "2f49c2b3",
		"memory": "4GB",
		"name": "New Name",
		"region": "europe-west1",
		"status": "updating",
		"tenant_id": "YOUR_TENANT_ID",
		"type": "enterprise-db"
	  }
	}`)
}

func TestUpdateMemoryAndName(t *testing.T) {
	helper := testutils.NewAuraTestHelper(t)
	defer helper.Close()

	instanceId := "2f49c2b3"

	mockHandler := helper.NewRequestHandlerMock(fmt.Sprintf("/v1/instances/%s", instanceId), http.StatusAccepted, `{
		"data": {
			"id": "2f49c2b3",
			"name": "New Name",
			"status": "updating",
			"connection_url": "YOUR_CONNECTION_URL",
			"tenant_id": "YOUR_TENANT_ID",
			"cloud_provider": "gcp",
			"memory": "8GB",
			"region": "europe-west1",
			"type": "enterprise-db"
		}
	}`)

	helper.ExecuteCommand(fmt.Sprintf(`instance update %s --name "New Name" --memory 8GB`, instanceId))

	mockHandler.AssertCalledTimes(1)
	mockHandler.AssertCalledWithMethod(http.MethodPatch)
	mockHandler.AssertCalledWithBody(`{"memory":"8GB","name":"New Name"}`)

	helper.AssertOutJson(`{
	  "data": {
		"cloud_provider": "gcp",
		"connection_url": "YOUR_CONNECTION_URL",
		"id": "2f49c2b3",
		"memory": "8GB",
		"name": "New Name",
		"region": "europe-west1",
		"status": "updating",
		"tenant_id": "YOUR_TENANT_ID",
		"type": "enterprise-db"
	  }
	}`)
}

func TestUpdateErrorsWithNoFlags(t *testing.T) {
	helper := testutils.NewAuraTestHelper(t)
	defer helper.Close()

	instanceId := "2f49c2b3"

	mockHandler := helper.NewRequestHandlerMock(fmt.Sprintf("/v1/instances/%s", instanceId), http.StatusAccepted, "")

	helper.ExecuteCommand(fmt.Sprintf(`instance update %s`, instanceId))

	mockHandler.AssertCalledTimes(0)

	helper.AssertErr(`Error: at least one of the flags in the group [memory name] is required
`)
}

func TestUpdateInstanceError(t *testing.T) {
	testCases := []struct {
		statusCode    int
		expectedError string
		returnBody    string
	}{
		{
			statusCode:    http.StatusNotFound,
			expectedError: "Error: [DB not found: 24d18db5]",
			returnBody: `{
			"errors": [
			  {
				"message": "DB not found: 24d18db5",
				"reason": "db-not-found"
			  }
			]
		  }`,
		},
		{
			statusCode:    http.StatusConflict,
			expectedError: "Error: [The database is current undergoing an operation: resuming]",
			returnBody: `{
				"errors": [
				  {
					"message": "The database is current undergoing an operation: resuming",
					"reason": "ongoing-database-operation"
				  }
				]
			}`,
		},
	}

	for _, testCase := range testCases {
		t.Run(fmt.Sprintf("StatusCode%d", testCase.statusCode), func(t *testing.T) {
			helper := testutils.NewAuraTestHelper(t)
			defer helper.Close()

			instanceId := "2f49c2b3"

			mockHandler := helper.NewRequestHandlerMock(fmt.Sprintf("/v1/instances/%s", instanceId), testCase.statusCode, testCase.returnBody)

			helper.ExecuteCommand(fmt.Sprintf(`instance update %s --name "New Name" --memory 8GB`, instanceId))

			mockHandler.AssertCalledTimes(1)
			mockHandler.AssertCalledWithMethod(http.MethodPatch)

			helper.AssertOut("")
			helper.AssertErr(testCase.expectedError)
		})
	}
}

func TestUpdateWithAwait(t *testing.T) {
	testCases := []struct {
		name         string
		flags        string
		pollStatuses []string
	}{
		{name: "Updating", flags: "--memory 16GB", pollStatuses: []string{"updating", "running"}},
		{name: "Resizing", flags: "--memory 16GB", pollStatuses: []string{"resizing", "running"}},
		{name: "RenameOnly", flags: `--name "New Name"`, pollStatuses: []string{"running"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			helper := testutils.NewAuraTestHelper(t)
			defer helper.Close()

			updateMock := helper.NewRequestHandlerMock("PATCH /v1/instances/2f49c2b3", http.StatusAccepted, `{
				"data": {"id": "2f49c2b3", "status": "updating"}
			}`)

			pollBody := `{"data": {"id": "2f49c2b3", "status": "%s"}}`
			getMock := helper.NewRequestHandlerMock("GET /v1/instances/2f49c2b3", http.StatusOK, fmt.Sprintf(pollBody, testCase.pollStatuses[0]))
			for _, status := range testCase.pollStatuses[1:] {
				getMock.AddResponse(http.StatusOK, fmt.Sprintf(pollBody, status))
			}

			helper.ExecuteCommand(fmt.Sprintf("instance update 2f49c2b3 %s --await", testCase.flags))

			updateMock.AssertCalledTimes(1)
			getMock.AssertCalledTimes(len(testCase.pollStatuses))

			helper.AssertErr("")
			helper.AssertOut(`
{
	"data": {
		"id": "2f49c2b3",
		"status": "updating"
	}
}
Waiting for instance to be ready...
Instance Status: running
`)
		})
	}
}

func TestUpdateWithAwaitErrors(t *testing.T) {
	updating := `{"data": {"id": "2f49c2b3", "status": "updating"}}`
	failure := `{"errors": [{"message": "Something went wrong", "reason": "internal"}]}`

	testCases := []struct {
		name          string
		updateStatus  int
		updateBody    string
		expectedGets  int
		expectedError string
	}{
		{
			name:          "UpdateRejected",
			updateStatus:  http.StatusConflict,
			updateBody:    failure,
			expectedGets:  0,
			expectedError: "Error: [Something went wrong]",
		},
		{
			name:          "NeverFinishes",
			updateStatus:  http.StatusAccepted,
			updateBody:    updating,
			expectedGets:  5,
			expectedError: "Error: hit max retries [5] polling",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			helper := testutils.NewAuraTestHelper(t)
			defer helper.Close()

			updateMock := helper.NewRequestHandlerMock("PATCH /v1/instances/2f49c2b3", testCase.updateStatus, testCase.updateBody)

			getMock := helper.NewRequestHandlerMock("GET /v1/instances/2f49c2b3", http.StatusOK, updating)
			for i := 1; i < testCase.expectedGets; i++ {
				getMock.AddResponse(http.StatusOK, updating)
			}

			helper.ExecuteCommand("instance update 2f49c2b3 --memory 16GB --await")

			updateMock.AssertCalledTimes(1)
			getMock.AssertCalledTimes(testCase.expectedGets)
			helper.AssertErr(testCase.expectedError)
		})
	}
}
