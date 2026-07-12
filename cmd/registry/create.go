package registry

import (
	"fmt"

	awsprovider "github.com/nitinchouhan1/cloudctl/internal/providers/aws"
	gcpprovider "github.com/nitinchouhan1/cloudctl/internal/providers/gcp"

	"github.com/spf13/cobra"
)

var (
	createProviderFlag string
	createProjectFlag  string
	createRegionFlag   string
	createFormatFlag   string
)

var CreateCmd = &cobra.Command{
	Use:   "create [repo-name]",
	Short: "Create a container registry / repository",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {

		name := args[0]

		provider, err := resolveProvider(createProviderFlag)
		if err != nil {
			return err
		}

		switch provider {
		case "aws":
			return awsprovider.CreateRepository(name, createRegionFlag)

		case "gcp":
			project, err := resolveGCPProject(createProjectFlag)
			if err != nil {
				return err
			}
			return gcpprovider.CreateRegistry(project, createRegionFlag, name, createFormatFlag)

		default:
			return fmt.Errorf("unsupported provider: %s", provider)
		}
	},
}

func init() {
	CreateCmd.Flags().StringVar(&createProviderFlag, "provider", "", "Cloud provider (aws or gcp); defaults to the currently logged-in provider")
	CreateCmd.Flags().StringVar(&createProjectFlag, "project", "", "GCP project ID; defaults to configured default project")
	CreateCmd.Flags().StringVar(&createRegionFlag, "region", "", "AWS region or GCP location (e.g. us-east-1 / us-central1); defaults to saved AWS region")
	CreateCmd.Flags().StringVar(&createFormatFlag, "format", "DOCKER", "GCP repository format: DOCKER, MAVEN, NPM, PYTHON, etc. (GCP only)")

	RegistryCmd.AddCommand(CreateCmd)
}
