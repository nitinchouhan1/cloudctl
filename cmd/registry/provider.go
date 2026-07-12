package registry

import (
	"fmt"

	"github.com/nitinchouhan1/cloudctl/internal/utils"
)

func resolveProvider(flagValue string) (string, error) {

	if flagValue != "" {
		switch flagValue {
		case "aws", "gcp":
			return flagValue, nil
		default:
			return "", fmt.Errorf("unsupported provider: %s (expected aws or gcp)", flagValue)
		}
	}

	cfgFile, err := utils.LoadConfig()
	if err != nil {
		return "", err
	}

	if cfgFile.CurrentProvider == "" {
		return "", fmt.Errorf("no provider specified and no current provider set; pass --provider or run 'cloudctl auth login'")
	}

	return cfgFile.CurrentProvider, nil
}

func resolveGCPProject(flagValue string) (string, error) {
	if flagValue != "" {
		return flagValue, nil
	}

	cfgFile, err := utils.LoadConfig()
	if err != nil {
		return "", err
	}

	if cfgFile.DefaultGCPProject == "" {
		return "", fmt.Errorf("no GCP project specified; pass --project or set default with 'cloudctl auth config set-project'")
	}

	return cfgFile.DefaultGCPProject, nil
}
