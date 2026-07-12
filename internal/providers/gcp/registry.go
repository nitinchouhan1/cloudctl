package gcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/nitinchouhan1/cloudctl/internal/model"
	"github.com/nitinchouhan1/cloudctl/internal/utils"
	"golang.org/x/oauth2"
	artifactregistry "google.golang.org/api/artifactregistry/v1"
	"google.golang.org/api/option"
)

func loadArtifactRegistryClient(ctx context.Context) (*artifactregistry.Service, error) {

	cfgFile, err := utils.LoadConfig()
	if err != nil {
		return nil, err
	}

	provider, ok := cfgFile.Providers["gcp"]
	if !ok {
		return nil, fmt.Errorf("not logged into GCP: run 'cloudctl auth login gcp' first")
	}

	oauthConfig := &oauth2.Config{
		ClientID:     model.GCP_CLIENT_ID,
		ClientSecret: model.GCP_CLIENT_SECRET,
		Endpoint: oauth2.Endpoint{
			TokenURL: "https://oauth2.googleapis.com/token",
		},
	}

	tokenSource := oauthConfig.TokenSource(
		ctx,
		&oauth2.Token{RefreshToken: provider.RefreshToken},
	)

	svc, err := artifactregistry.NewService(ctx, option.WithTokenSource(tokenSource))
	if err != nil {
		return nil, fmt.Errorf("failed to create Artifact Registry client: %w", err)
	}

	return svc, nil
}

// ListRegistries lists Artifact Registry repositories for the given project.
// Pass location="" to list across all locations (uses the "-" wildcard).
func ListRegistries(projectID string, location string) error {

	projectID, err := resolveProjectID(projectID)
	if err != nil {
		return err
	}

	if location == "" {
		location = "-"
	}

	ctx := context.Background()

	svc, err := loadArtifactRegistryClient(ctx)
	if err != nil {
		return err
	}

	parent := fmt.Sprintf("projects/%s/locations/%s", projectID, location)

	resp, err := svc.Projects.Locations.Repositories.List(parent).Do()
	if err != nil {
		return fmt.Errorf("failed to list repositories: %w", err)
	}

	if len(resp.Repositories) == 0 {
		fmt.Println("No Artifact Registry repositories found.")
		return nil
	}

	fmt.Printf("%-40s %-10s %s\n", "NAME", "FORMAT", "LOCATION")
	for _, repo := range resp.Repositories {
		shortName, loc := parseRepoName(repo.Name)
		fmt.Printf("%-40s %-10s %s\n", shortName, repo.Format, loc)
	}

	return nil
}

// CreateRegistry creates a new Artifact Registry repository.
// format defaults to DOCKER if empty.
func CreateRegistry(projectID string, location string, name string, format string) error {

	if name == "" {
		return fmt.Errorf("repository name is required")
	}
	if location == "" {
		return fmt.Errorf("location is required: pass --region (e.g. us-central1)")
	}

	projectID, err := resolveProjectID(projectID)
	if err != nil {
		return err
	}

	if format == "" {
		format = "DOCKER"
	}

	ctx := context.Background()

	svc, err := loadArtifactRegistryClient(ctx)
	if err != nil {
		return err
	}

	parent := fmt.Sprintf("projects/%s/locations/%s", projectID, location)

	_, err = svc.Projects.Locations.Repositories.Create(parent, &artifactregistry.Repository{
		Format: format,
	}).RepositoryId(name).Do()
	if err != nil {
		return fmt.Errorf("failed to create repository %q: %w", name, err)
	}

	fmt.Printf("✓ Created Artifact Registry repository %q (format: %s, location: %s)\n", name, format, location)

	return nil
}

// DeleteRegistry deletes an Artifact Registry repository.
func DeleteRegistry(projectID string, location string, name string) error {

	if name == "" {
		return fmt.Errorf("repository name is required")
	}
	if location == "" {
		return fmt.Errorf("location is required: pass --region (e.g. us-central1)")
	}

	projectID, err := resolveProjectID(projectID)
	if err != nil {
		return err
	}

	ctx := context.Background()

	svc, err := loadArtifactRegistryClient(ctx)
	if err != nil {
		return err
	}

	repoPath := fmt.Sprintf("projects/%s/locations/%s/repositories/%s", projectID, location, name)

	op, err := svc.Projects.Locations.Repositories.Delete(repoPath).Do()
	if err != nil {
		return fmt.Errorf("failed to delete repository %q: %w", name, err)
	}
	if op.Error != nil {
		return fmt.Errorf("delete repository %q failed: %s", name, op.Error.Message)
	}

	fmt.Printf("✓ Deleted Artifact Registry repository %q\n", name)

	return nil
}

// ListImages lists Docker images in the given Artifact Registry repository.
func ListImages(projectID string, location string, repoName string) error {

	if repoName == "" {
		return fmt.Errorf("repository name is required")
	}
	if location == "" {
		return fmt.Errorf("location is required: pass --region (e.g. us-central1)")
	}

	projectID, err := resolveProjectID(projectID)
	if err != nil {
		return err
	}

	ctx := context.Background()

	svc, err := loadArtifactRegistryClient(ctx)
	if err != nil {
		return err
	}

	parent := fmt.Sprintf("projects/%s/locations/%s/repositories/%s", projectID, location, repoName)

	resp, err := svc.Projects.Locations.Repositories.DockerImages.List(parent).Do()
	if err != nil {
		return fmt.Errorf("failed to list images in %q: %w", repoName, err)
	}

	if len(resp.DockerImages) == 0 {
		fmt.Println("No Docker images found.")
		return nil
	}

	fmt.Printf("%-60s %-30s %s\n", "URI", "TAGS", "UPLOAD TIME")
	for _, img := range resp.DockerImages {
		tags := strings.Join(img.Tags, ", ")
		if tags == "" {
			tags = "<untagged>"
		}
		fmt.Printf("%-60s %-30s %s\n", img.Uri, tags, img.UploadTime)
	}

	return nil
}

// parseRepoName extracts the short name and location from a full Artifact
// Registry repository resource name:
// projects/PROJECT/locations/LOCATION/repositories/NAME
func parseRepoName(fullName string) (name, location string) {
	parts := strings.Split(fullName, "/")
	if len(parts) >= 6 {
		return parts[5], parts[3]
	}
	return fullName, ""
}
