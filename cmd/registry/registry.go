package registry

import (
	"github.com/spf13/cobra"
)

// RegistryCmd is the parent command for all registry-related subcommands:
//
//	cloudctl registry list
//	cloudctl registry create
//	cloudctl registry delete
//	cloudctl registry list-images
var RegistryCmd = &cobra.Command{
	Use:   "registry",
	Short: "Manage container registries (ECR / GCP Artifact Registry)",
}
