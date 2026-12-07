// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

package instance_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/neo4j/cli/neo4j-cli/aura/internal/test/testutils"
)

func TestPauseInstance(t *testing.T) {
	helper := testutils.NewAuraTestHelper(t)
	defer helper.Close()

	instanceId := "2f49c2b3"

	mockHandler := helper.NewRequestHandlerMock(fmt.Sprintf("/v1/instances/%s/pause", instanceId), http.StatusAccepted, `{
		"data": {
		  "id": "2f49c2b3",
		  "name": "Production",
		  "status": "pausing",
		  "connection_url": "YOUR_CONNECTION_URL",
		  "tenant_id": "YOUR_TENANT_ID",
		  "cloud_provider": "gcp",
		  "memory": "8GB",
		  "region": "europe-west1",
		  "type": "enterprise-db"
		}
	  }`)

	helper.ExecuteCommand(fmt.Sprintf("instance pause %s", instanceId))

	mockHandler.AssertCalledTimes(1)
	mockHandler.AssertCalledWithMethod(http.MethodPost)

	helper.AssertOutJson(`{
	  "data": {
		"cloud_provider": "gcp",
		"connection_url": "YOUR_CONNECTION_URL",
		"id": "2f49c2b3",
		"memory": "8GB",
		"name": "Production",
		"region": "europe-west1",
		"status": "pausing",
		"tenant_id": "YOUR_TENANT_ID",
		"type": "enterprise-db"
	  }
	}`)
}

func TestPauseInstanceError(t *testing.T) {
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

			mockHandler := helper.NewRequestHandlerMock(fmt.Sprintf("/v1/instances/%s/pause", instanceId), testCase.statusCode, testCase.returnBody)

			helper.ExecuteCommand(fmt.Sprintf(`instance pause %s`, instanceId))

			mockHandler.AssertCalledTimes(1)
			mockHandler.AssertCalledWithMethod(http.MethodPost)

			helper.AssertOut("")
			helper.AssertErr(testCase.expectedError)
		})
	}
}

func TestPauseInstanceWithAwait(t *testing.T) {
	helper := testutils.NewAuraTestHelper(t)
	defer helper.Close()

	pauseMock := helper.NewRequestHandlerMock("POST /v1/instances/2f49c2b3/pause", http.StatusAccepted, `{
		"data": {"id": "2f49c2b3", "status": "pausing"}
	}`)

	getMock := helper.NewRequestHandlerMock("GET /v1/instances/2f49c2b3", http.StatusOK, `{
		"data": {"id": "2f49c2b3", "status": "pausing"}
	}`).AddResponse(http.StatusOK, `{
		"data": {"id": "2f49c2b3", "status": "paused"}
	}`)

	helper.ExecuteCommand("instance pause 2f49c2b3 --await")

	pauseMock.AssertCalledTimes(1)
	getMock.AssertCalledTimes(2)

	helper.AssertErr("")
	helper.AssertOut(`
{
	"data": {
		"id": "2f49c2b3",
		"status": "pausing"
	}
}
Waiting for instance to be paused...
Instance Status: paused
`)
}

func TestPauseInstanceWithAwaitErrors(t *testing.T) {
	pausing := `{"data": {"id": "2f49c2b3", "status": "pausing"}}`
	failure := `{"errors": [{"message": "Something went wrong", "reason": "internal"}]}`

	testCases := []struct {
		name          string
		pauseStatus   int
		pauseBody     string
		getStatus     int
		getBody       string
		expectedGets  int
		expectedError string
	}{
		{
			name:          "PauseRejected",
			pauseStatus:   http.StatusConflict,
			pauseBody:     failure,
			getStatus:     http.StatusOK,
			getBody:       pausing,
			expectedGets:  0,
			expectedError: "Error: [Something went wrong]",
		},
		{
			name:          "NeverFinishes",
			pauseStatus:   http.StatusAccepted,
			pauseBody:     pausing,
			getStatus:     http.StatusOK,
			getBody:       pausing,
			expectedGets:  5,
			expectedError: "Error: hit max retries [5] polling",
		},
		{
			name:          "PollFails",
			pauseStatus:   http.StatusAccepted,
			pauseBody:     pausing,
			getStatus:     http.StatusInternalServerError,
			getBody:       failure,
			expectedGets:  1,
			expectedError: "Error: error polling: [Something went wrong]",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			helper := testutils.NewAuraTestHelper(t)
			defer helper.Close()

			pauseMock := helper.NewRequestHandlerMock("POST /v1/instances/2f49c2b3/pause", testCase.pauseStatus, testCase.pauseBody)

			getMock := helper.NewRequestHandlerMock("GET /v1/instances/2f49c2b3", testCase.getStatus, testCase.getBody)
			for i := 1; i < testCase.expectedGets; i++ {
				getMock.AddResponse(testCase.getStatus, testCase.getBody)
			}

			helper.ExecuteCommand("instance pause 2f49c2b3 --await")

			pauseMock.AssertCalledTimes(1)
			getMock.AssertCalledTimes(testCase.expectedGets)
			helper.AssertErr(testCase.expectedError)
		})
	}
}
