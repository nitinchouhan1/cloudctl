package registry

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	awsprovider "github.com/nitinchouhan1/cloudctl/internal/providers/aws"
	gcpprovider "github.com/nitinchouhan1/cloudctl/internal/providers/gcp"

	"github.com/spf13/cobra"
)

var (
	deleteProviderFlag string
	deleteProjectFlag  string
	deleteRegionFlag   string
	deleteForceFlag    bool
	deleteYesFlag      bool
)

var DeleteCmd = &cobra.Command{
	Use:   "delete [repo-name]",
	Short: "Delete a container registry / repository",
	Args:  cobra.ExactArgs(1),

	RunE: func(cmd *cobra.Command, args []string) error {

		name := args[0]

		provider, err := resolveProvider(deleteProviderFlag)
		if err != nil {
			return err
		}

		if !deleteYesFlag {
			reader := bufio.NewReader(os.Stdin)
			fmt.Printf("Are you sure you want to delete repository %q? [y/N]: ", name)
			answer, _ := reader.ReadString('\n')
			answer = strings.ToLower(strings.TrimSpace(answer))
			if answer != "y" && answer != "yes" {
				fmt.Println("Aborted.")
				return nil
			}
		}

		switch provider {
		case "aws":
			return awsprovider.DeleteRepository(name, deleteRegionFlag, deleteForceFlag)

		case "gcp":
			project, err := resolveGCPProject(deleteProjectFlag)
			if err != nil {
				return err
			}
			return gcpprovider.DeleteRegistry(project, deleteRegionFlag, name)

		default:
			return fmt.Errorf("unsupported provider: %s", provider)
		}
	},
}

func init() {
	DeleteCmd.Flags().StringVar(&deleteProviderFlag, "provider", "", "Cloud provider (aws or gcp); defaults to the currently logged-in provider")
	DeleteCmd.Flags().StringVar(&deleteProjectFlag, "project", "", "GCP project ID; defaults to configured default project")
	DeleteCmd.Flags().StringVar(&deleteRegionFlag, "region", "", "AWS region or GCP location; defaults to saved AWS region")
	DeleteCmd.Flags().BoolVar(&deleteForceFlag, "force", false, "Force delete: also remove all images inside the repository first (AWS only)")
	DeleteCmd.Flags().BoolVarP(&deleteYesFlag, "yes", "y", false, "Skip the confirmation prompt")

	RegistryCmd.AddCommand(DeleteCmd)
}
