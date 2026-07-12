package aws

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ecr"
	"github.com/nitinchouhan1/cloudctl/internal/utils"
)

func loadECRClient(region string) (*ecr.Client, string, error) {

	cfgFile, err := utils.LoadConfig()
	if err != nil {
		return nil, "", err
	}

	provider, ok := cfgFile.Providers["aws"]
	if !ok {
		return nil, "", fmt.Errorf("not logged into AWS: run 'cloudctl auth login aws' first")
	}

	selectedRegion := region
	if selectedRegion == "" {
		selectedRegion = provider.Region
	}

	cfg, err := awsconfig.LoadDefaultConfig(
		context.Background(),
		awsconfig.WithRegion(selectedRegion),
		awsconfig.WithCredentialsProvider(
			aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
				return aws.Credentials{
					AccessKeyID:     provider.AccessKeyID,
					SecretAccessKey: provider.SecretAccessKey,
				}, nil
			}),
		),
	)
	if err != nil {
		return nil, "", err
	}

	return ecr.NewFromConfig(cfg), selectedRegion, nil
}

// ListRepositories lists all ECR repositories in the logged-in AWS account.
func ListRepositories(region string) error {
	client, _, err := loadECRClient(region)
	if err != nil {
		return err
	}

	out, err := client.DescribeRepositories(context.Background(), &ecr.DescribeRepositoriesInput{})
	if err != nil {
		return fmt.Errorf("failed to list repositories: %w", err)
	}

	if len(out.Repositories) == 0 {
		fmt.Println("No ECR repositories found.")
		return nil
	}

	fmt.Printf("%-45s %-15s %s\n", "NAME", "REGION", "URI")
	for _, repo := range out.Repositories {
		region := regionFromARN(aws.ToString(repo.RepositoryArn))
		fmt.Printf("%-45s %-15s %s\n",
			aws.ToString(repo.RepositoryName),
			region,
			aws.ToString(repo.RepositoryUri),
		)
	}

	return nil
}

// CreateRepository creates a new ECR repository with the given name.
func CreateRepository(name string, region string) error {

	if name == "" {
		return fmt.Errorf("repository name is required")
	}

	client, _, err := loadECRClient(region)
	if err != nil {
		return err
	}

	out, err := client.CreateRepository(context.Background(), &ecr.CreateRepositoryInput{
		RepositoryName: aws.String(name),
	})
	if err != nil {
		return fmt.Errorf("failed to create repository %q: %w", name, err)
	}

	uri := ""
	if out.Repository != nil {
		uri = aws.ToString(out.Repository.RepositoryUri)
	}
	fmt.Printf("✓ Created ECR repository %q\n  URI: %s\n", name, uri)

	return nil
}

// DeleteRepository deletes an ECR repository. Pass force=true to also delete
// all images inside it first.
func DeleteRepository(name string, region string, force bool) error {

	if name == "" {
		return fmt.Errorf("repository name is required")
	}

	client, _, err := loadECRClient(region)
	if err != nil {
		return err
	}

	_, err = client.DeleteRepository(context.Background(), &ecr.DeleteRepositoryInput{
		RepositoryName: aws.String(name),
		Force:          force,
	})
	if err != nil {
		return fmt.Errorf("failed to delete repository %q: %w", name, err)
	}

	fmt.Printf("✓ Deleted ECR repository %q\n", name)

	return nil
}

// ListImages lists all images in the given ECR repository.
func ListImages(repoName string) error {

	if repoName == "" {
		return fmt.Errorf("repository name is required")
	}

	client, _, err := loadECRClient("")
	if err != nil {
		return err
	}

	out, err := client.DescribeImages(context.Background(), &ecr.DescribeImagesInput{
		RepositoryName: aws.String(repoName),
	})
	if err != nil {
		return fmt.Errorf("failed to list images in %q: %w", repoName, err)
	}

	if len(out.ImageDetails) == 0 {
		fmt.Println("No images found.")
		return nil
	}

	fmt.Printf("%-30s %-72s %12s %s\n", "TAG", "DIGEST", "SIZE (bytes)", "PUSHED AT")
	for _, img := range out.ImageDetails {
		tag := "<untagged>"
		if len(img.ImageTags) > 0 {
			tag = img.ImageTags[0]
		}
		sizeBytes := int64(0)
		if img.ImageSizeInBytes != nil {
			sizeBytes = *img.ImageSizeInBytes
		}
		pushed := ""
		if img.ImagePushedAt != nil {
			pushed = img.ImagePushedAt.Local().Format("2006-01-02 15:04:05")
		}
		fmt.Printf("%-30s %-72s %12d %s\n",
			tag,
			aws.ToString(img.ImageDigest),
			sizeBytes,
			pushed,
		)
	}

	return nil
}

// regionFromARN extracts the region segment from an ARN such as
// arn:aws:ecr:us-east-1:123456789012:repository/myrepo.
func regionFromARN(arn string) string {
	parts := strings.Split(arn, ":")
	if len(parts) >= 4 {
		return parts[3]
	}
	return ""
}
