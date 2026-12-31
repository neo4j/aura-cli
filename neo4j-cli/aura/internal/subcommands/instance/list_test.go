// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

package instance_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/neo4j/cli/neo4j-cli/aura/internal/test/testutils"
)

func TestListInstances(t *testing.T) {
	helper := testutils.NewAuraTestHelper(t)
	defer helper.Close()

	mockHandler := helper.NewRequestHandlerMock("/v1/instances", http.StatusOK, `{
			"data": [
				{
					"id": "2f49c2b3",
					"name": "Production",
					"tenant_id": "YOUR_TENANT_ID",
					"cloud_provider": "gcp"
				},
				{
					"id": "b51dc964",
					"name": "Instance01",
					"tenant_id": "YOUR_TENANT_ID",
					"cloud_provider": "aws"
				},
				{
					"id": "432392ae",
					"name": "Recommendations",
					"tenant_id": "YOUR_TENANT_ID",
					"cloud_provider": "azure"
				},
				{
					"id": "524b7d8d",
					"name": "Northwind",
					"tenant_id": "YOUR_TENANT_ID",
					"cloud_provider": "gcp"
				}
			]
		}`)

	helper.ExecuteCommand("instance list")

	mockHandler.AssertCalledTimes(1)
	mockHandler.AssertCalledWithMethod(http.MethodGet)

	helper.AssertOutJson(`{
	  "data": [
		{
		  "cloud_provider": "gcp",
		  "id": "2f49c2b3",
		  "name": "Production",
		  "tenant_id": "YOUR_TENANT_ID"
		},
		{
		  "cloud_provider": "aws",
		  "id": "b51dc964",
		  "name": "Instance01",
		  "tenant_id": "YOUR_TENANT_ID"
		},
		{
		  "cloud_provider": "azure",
		  "id": "432392ae",
		  "name": "Recommendations",
		  "tenant_id": "YOUR_TENANT_ID"
		},
		{
		  "cloud_provider": "gcp",
		  "id": "524b7d8d",
		  "name": "Northwind",
		  "tenant_id": "YOUR_TENANT_ID"
		}
	  ]
	}`)
}

func TestListInstancesWithTenantId(t *testing.T) {
	helper := testutils.NewAuraTestHelper(t)
	defer helper.Close()

	mockHandler := helper.NewRequestHandlerMock("/v1/instances", http.StatusOK, `{
			"data": [
				{
					"id": "2f49c2b3",
					"name": "Production",
					"tenant_id": "YOUR_TENANT_ID",
					"cloud_provider": "gcp"
				},
				{
					"id": "b51dc964",
					"name": "Instance01",
					"tenant_id": "YOUR_TENANT_ID",
					"cloud_provider": "aws"
				},
				{
					"id": "432392ae",
					"name": "Recommendations",
					"tenant_id": "YOUR_TENANT_ID",
					"cloud_provider": "azure"
				},
				{
					"id": "524b7d8d",
					"name": "Northwind",
					"tenant_id": "YOUR_TENANT_ID",
					"cloud_provider": "gcp"
				}
			]
		}`)

	helper.ExecuteCommand("instance list --tenant-id my-tenant-id")

	mockHandler.AssertCalledTimes(1)
	mockHandler.AssertCalledWithMethod(http.MethodGet)
	mockHandler.AssertCalledWithQueryParam("tenantId", "my-tenant-id")

	helper.AssertOutJson(`{
	  "data": [
		{
		  "cloud_provider": "gcp",
		  "id": "2f49c2b3",
		  "name": "Production",
		  "tenant_id": "YOUR_TENANT_ID"
		},
		{
		  "cloud_provider": "aws",
		  "id": "b51dc964",
		  "name": "Instance01",
		  "tenant_id": "YOUR_TENANT_ID"
		},
		{
		  "cloud_provider": "azure",
		  "id": "432392ae",
		  "name": "Recommendations",
		  "tenant_id": "YOUR_TENANT_ID"
		},
		{
		  "cloud_provider": "gcp",
		  "id": "524b7d8d",
		  "name": "Northwind",
		  "tenant_id": "YOUR_TENANT_ID"
		}
	  ]
	}`)
}

func TestListCustomerManagedKeysWithInvalidOutput(t *testing.T) {
	helper := testutils.NewAuraTestHelper(t)
	defer helper.Close()

	helper.ExecuteCommand("instance list --output invalid")

	helper.AssertErr("Error: invalid output value specified: invalid")
}

const listTwoInstancesResponse = `{
		"data": [
			{
				"id": "2f49c2b3",
				"name": "Production",
				"tenant_id": "YOUR_TENANT_ID",
				"cloud_provider": "gcp"
			},
			{
				"id": "b51dc964",
				"name": "Instance01",
				"tenant_id": "YOUR_TENANT_ID",
				"cloud_provider": "aws"
			}
		]
	}`

func TestListInstancesWithShort(t *testing.T) {
	for _, outputFlag := range []string{"", "--output json", "--output table"} {
		t.Run(fmt.Sprintf("output flag %q", outputFlag), func(t *testing.T) {
			helper := testutils.NewAuraTestHelper(t)
			defer helper.Close()

			mockHandler := helper.NewRequestHandlerMock("/v1/instances", http.StatusOK, listTwoInstancesResponse)

			helper.ExecuteCommand(fmt.Sprintf("instance list --short --tenant-id my-tenant-id %s", outputFlag))

			mockHandler.AssertCalledTimes(1)
			mockHandler.AssertCalledWithMethod(http.MethodGet)
			mockHandler.AssertCalledWithQueryParam("tenantId", "my-tenant-id")

			helper.AsssertOk()
			helper.AssertOut(`
2f49c2b3
b51dc964
`)
		})
	}
}

func TestListInstancesWithDetail(t *testing.T) {
	helper := testutils.NewAuraTestHelper(t)
	defer helper.Close()

	listMock := helper.NewRequestHandlerMock("/v1/instances", http.StatusOK, listTwoInstancesResponse)
	getMock1 := helper.NewRequestHandlerMock("/v1/instances/2f49c2b3", http.StatusOK, `{
			"data": {
				"id": "2f49c2b3",
				"name": "Production",
				"status": "running",
				"tenant_id": "YOUR_TENANT_ID",
				"cloud_provider": "gcp",
				"connection_url": "YOUR_CONNECTION_URL",
				"metrics_integration_url": "YOUR_METRICS_INTEGRATION_ENDPOINT",
				"region": "europe-west1",
				"type": "enterprise-db",
				"memory": "8GB",
				"storage": "16GB"
			}
		}`)
	getMock2 := helper.NewRequestHandlerMock("/v1/instances/b51dc964", http.StatusOK, `{
			"data": {
				"id": "b51dc964",
				"name": "Instance01",
				"status": "paused",
				"tenant_id": "YOUR_TENANT_ID",
				"cloud_provider": "aws",
				"connection_url": "YOUR_CONNECTION_URL",
				"region": "us-east-1",
				"type": "professional-db",
				"memory": "4GB",
				"storage": "8GB"
			}
		}`)

	helper.ExecuteCommand("instance list --detail")

	listMock.AssertCalledTimes(1)
	getMock1.AssertCalledTimes(1)
	getMock1.AssertCalledWithMethod(http.MethodGet)
	getMock2.AssertCalledTimes(1)
	getMock2.AssertCalledWithMethod(http.MethodGet)

	helper.AsssertOk()
	helper.AssertOutJson(`{
	  "data": [
		{
		  "cloud_provider": "gcp",
		  "connection_url": "YOUR_CONNECTION_URL",
		  "id": "2f49c2b3",
		  "memory": "8GB",
		  "metrics_integration_url": "YOUR_METRICS_INTEGRATION_ENDPOINT",
		  "name": "Production",
		  "region": "europe-west1",
		  "status": "running",
		  "storage": "16GB",
		  "tenant_id": "YOUR_TENANT_ID",
		  "type": "enterprise-db"
		},
		{
		  "cloud_provider": "aws",
		  "connection_url": "YOUR_CONNECTION_URL",
		  "id": "b51dc964",
		  "memory": "4GB",
		  "name": "Instance01",
		  "region": "us-east-1",
		  "status": "paused",
		  "storage": "8GB",
		  "tenant_id": "YOUR_TENANT_ID",
		  "type": "professional-db"
		}
	  ]
	}`)
}

func TestListInstancesWithDetailAndTableOutput(t *testing.T) {
	helper := testutils.NewAuraTestHelper(t)
	defer helper.Close()

	helper.NewRequestHandlerMock("/v1/instances", http.StatusOK, listTwoInstancesResponse)
	helper.NewRequestHandlerMock("/v1/instances/2f49c2b3", http.StatusOK, `{
			"data": {
				"id": "2f49c2b3",
				"name": "Production",
				"status": "running",
				"tenant_id": "YOUR_TENANT_ID",
				"cloud_provider": "gcp",
				"connection_url": "YOUR_CONNECTION_URL",
				"metrics_integration_url": "YOUR_METRICS_INTEGRATION_ENDPOINT",
				"region": "europe-west1",
				"type": "enterprise-db",
				"memory": "8GB",
				"storage": "16GB"
			}
		}`)
	helper.NewRequestHandlerMock("/v1/instances/b51dc964", http.StatusOK, `{
			"data": {
				"id": "b51dc964",
				"name": "Instance01",
				"status": "paused",
				"tenant_id": "YOUR_TENANT_ID",
				"cloud_provider": "aws",
				"connection_url": "YOUR_CONNECTION_URL",
				"region": "us-east-1",
				"type": "professional-db",
				"memory": "4GB",
				"storage": "8GB"
			}
		}`)

	helper.ExecuteCommand("instance list --detail --output table")

	helper.AsssertOk()
	helper.AssertOut(`
┌──────────┬────────────┬────────────────┬─────────┬─────────────────────┬────────────────┬──────────────┬─────────────────┬────────┬─────────┬─────────────────────────┬───────────────────────────────────┐
│ ID       │ NAME       │ TENANT_ID      │ STATUS  │ CONNECTION_URL      │ CLOUD_PROVIDER │ REGION       │ TYPE            │ MEMORY │ STORAGE │ CUSTOMER_MANAGED_KEY_ID │ METRICS_INTEGRATION_URL           │
├──────────┼────────────┼────────────────┼─────────┼─────────────────────┼────────────────┼──────────────┼─────────────────┼────────┼─────────┼─────────────────────────┼───────────────────────────────────┤
│ 2f49c2b3 │ Production │ YOUR_TENANT_ID │ running │ YOUR_CONNECTION_URL │ gcp            │ europe-west1 │ enterprise-db   │ 8GB    │ 16GB    │                         │ YOUR_METRICS_INTEGRATION_ENDPOINT │
│ b51dc964 │ Instance01 │ YOUR_TENANT_ID │ paused  │ YOUR_CONNECTION_URL │ aws            │ us-east-1    │ professional-db │ 4GB    │ 8GB     │                         │                                   │
└──────────┴────────────┴────────────────┴─────────┴─────────────────────┴────────────────┴──────────────┴─────────────────┴────────┴─────────┴─────────────────────────┴───────────────────────────────────┘
`)
}

func TestListInstancesWithDetailWhenGetFails(t *testing.T) {
	helper := testutils.NewAuraTestHelper(t)
	defer helper.Close()

	helper.NewRequestHandlerMock("/v1/instances", http.StatusOK, listTwoInstancesResponse)
	getMock1 := helper.NewRequestHandlerMock("/v1/instances/2f49c2b3", http.StatusNotFound, `{
		"errors": [
			{
			"message": "DB not found: 2f49c2b3",
			"reason": "db-not-found"
			}
		]
	}`)
	getMock2 := helper.NewRequestHandlerMock("/v1/instances/b51dc964", http.StatusOK, `{"data": {"id": "b51dc964"}}`)

	helper.ExecuteCommand("instance list --detail")

	getMock1.AssertCalledTimes(1)
	getMock2.AssertCalledTimes(0)

	helper.AssertErr("Error: [DB not found: 2f49c2b3]")
	helper.AssertOut("")
}

func TestListInstancesWithDetailAndShort(t *testing.T) {
	helper := testutils.NewAuraTestHelper(t)
	defer helper.Close()

	mockHandler := helper.NewRequestHandlerMock("/v1/instances", http.StatusOK, listTwoInstancesResponse)

	helper.ExecuteCommand("instance list --detail --short")

	mockHandler.AssertCalledTimes(0)

	helper.AssertErr("Error: if any flags in the group [detail short] are set none of the others can be; [detail short] were all set")
}
