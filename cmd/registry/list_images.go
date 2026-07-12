package registry

import (
	"fmt"

	awsprovider "github.com/nitinchouhan1/cloudctl/internal/providers/aws"
	gcpprovider "github.com/nitinchouhan1/cloudctl/internal/providers/gcp"

	"github.com/spf13/cobra"
)

var (
	listImagesProviderFlag string
	listImagesProjectFlag  string
	listImagesRegionFlag   string
)

var ListImagesCmd = &cobra.Command{
	Use:   "list-images [repo-name]",
	Short: "List images in a container registry / repository",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {

		repoName := args[0]

		provider, err := resolveProvider(listImagesProviderFlag)
		if err != nil {
			return err
		}

		switch provider {
		case "aws":
			return awsprovider.ListImages(repoName)

		case "gcp":
			project, err := resolveGCPProject(listImagesProjectFlag)
			if err != nil {
				return err
			}
			return gcpprovider.ListImages(project, listImagesRegionFlag, repoName)

		default:
			return fmt.Errorf("unsupported provider: %s", provider)
		}
	},
}

func init() {
	ListImagesCmd.Flags().StringVar(&listImagesProviderFlag, "provider", "", "Cloud provider (aws or gcp); defaults to the currently logged-in provider")
	ListImagesCmd.Flags().StringVar(&listImagesProjectFlag, "project", "", "GCP project ID; defaults to configured default project")
	ListImagesCmd.Flags().StringVar(&listImagesRegionFlag, "region", "", "GCP location where the repository lives (e.g. us-central1)")

	RegistryCmd.AddCommand(ListImagesCmd)
}
