package registry

import (
	"fmt"

	awsprovider "github.com/nitinchouhan1/cloudctl/internal/providers/aws"
	gcpprovider "github.com/nitinchouhan1/cloudctl/internal/providers/gcp"

	"github.com/spf13/cobra"
)

var (
	listProviderFlag string
	listProjectFlag  string
	listRegionFlag   string
)

var ListCmd = &cobra.Command{
	Use:   "list",
	Short: "List container registries / repositories",

	RunE: func(cmd *cobra.Command, args []string) error {

		provider, err := resolveProvider(listProviderFlag)
		if err != nil {
			return err
		}

		switch provider {
		case "aws":
			return awsprovider.ListRepositories(listRegionFlag)

		case "gcp":
			project, err := resolveGCPProject(listProjectFlag)
			if err != nil {
				return err
			}
			return gcpprovider.ListRegistries(project, listRegionFlag)

		default:
			return fmt.Errorf("unsupported provider: %s", provider)
		}
	},
}

func init() {
	ListCmd.Flags().StringVar(&listProviderFlag, "provider", "", "Cloud provider (aws or gcp); defaults to the currently logged-in provider")
	ListCmd.Flags().StringVar(&listProjectFlag, "project", "", "GCP project ID; defaults to configured default project")
	ListCmd.Flags().StringVar(&listRegionFlag, "region", "", "GCP location to filter by (e.g. us-central1); omit to list all locations")

	RegistryCmd.AddCommand(ListCmd)
}
