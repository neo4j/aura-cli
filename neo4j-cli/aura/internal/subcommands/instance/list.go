// Copyright (c) "Neo4j"
// Neo4j Sweden AB [http://neo4j.com]

package instance

import (
	"fmt"
	"net/http"

	"github.com/neo4j/cli/common/clicfg"
	"github.com/neo4j/cli/neo4j-cli/aura/internal/api"
	"github.com/neo4j/cli/neo4j-cli/aura/internal/output"
	"github.com/spf13/cobra"
)

func NewListCmd(cfg *clicfg.Config) *cobra.Command {
	var (
		tenantId string
		detail   bool
		short    bool
	)

	const (
		detailFlag = "detail"
		shortFlag  = "short"
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "Returns a list of instances",
		Long: `This subcommand returns a list containing a summary of each of your Aura instances. To find out more about a specific instance, retrieve the details using the get subcommand.

You can filter instances in a particular tenant using --tenant-id. If the tenant flag is not specified, this subcommand lists all instances a user has access to across all tenants.

Use --detail to get the full details of every instance, the same as running the get subcommand for each one. This makes one extra request per instance.

Use --short to print only the instance IDs, one per line, which is useful for scripting. The --output flag is ignored when --short is set.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "/instances"

			queryParams := make(map[string]string)
			if tenantId != "" {
				queryParams["tenantId"] = tenantId
			}

			cmd.SilenceUsage = true
			resBody, statusCode, err := api.MakeRequest(cfg, path, &api.RequestConfig{
				Method:      http.MethodGet,
				QueryParams: queryParams,
			})
			if err != nil {
				return err
			}

			if statusCode == http.StatusOK {
				switch {
				case short:
					printInstanceIds(cmd, resBody)
				case detail:
					return printInstanceDetails(cmd, cfg, resBody)
				default:
					output.PrintBody(cmd, cfg, resBody, []string{"id", "name", "tenant_id", "cloud_provider"})
				}
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&tenantId, "tenant-id", "", "An optional Tenant ID to filter instances in a tenant")
	cmd.Flags().BoolVar(&detail, detailFlag, false, "Returns the full details of each instance, making one extra request per instance")
	cmd.Flags().BoolVar(&short, shortFlag, false, "Prints only the instance IDs, one per line")

	cmd.MarkFlagsMutuallyExclusive(detailFlag, shortFlag)

	return cmd
}

func printInstanceIds(cmd *cobra.Command, resBody []byte) {
	for _, instance := range api.ParseBody(resBody).AsArray() {
		cmd.Println(instance["id"])
	}
}

func printInstanceDetails(cmd *cobra.Command, cfg *clicfg.Config, resBody []byte) error {
	instances := api.ParseBody(resBody).AsArray()
	details := make([]map[string]any, 0, len(instances))

	for _, instance := range instances {
		path := fmt.Sprintf("/instances/%s", instance["id"])
		getResBody, statusCode, err := api.MakeRequest(cfg, path, &api.RequestConfig{
			Method: http.MethodGet,
		})
		if err != nil {
			return err
		}
		if statusCode != http.StatusOK {
			continue
		}

		instanceDetails, err := api.ParseBody(getResBody).GetSingleOrError()
		if err != nil {
			return err
		}
		details = append(details, instanceDetails)
	}

	output.PrintBodyMap(cmd, cfg, api.NewListResponseData(details), detailFields(details))
	return nil
}
