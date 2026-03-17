package deployer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// LocalDeployer writes page HTML to a local directory and returns a URL
// served by the backend's static file server.
type LocalDeployer struct {
	deployedDir   string
	publicBaseURL string
}

func NewLocalDeployer(deployedDir, publicBaseURL string) *LocalDeployer {
	return &LocalDeployer{
		deployedDir:   deployedDir,
		publicBaseURL: publicBaseURL,
	}
}

func (d *LocalDeployer) Deploy(_ context.Context, pageID string, assets DeployAssets) (string, error) {
	dir := filepath.Join(d.deployedDir, pageID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("create deploy dir: %w", err)
	}

	indexPath := filepath.Join(dir, "index.html")
	if err := os.WriteFile(indexPath, []byte(assets.HTML), 0644); err != nil {
		return "", fmt.Errorf("write index.html: %w", err)
	}

	publicURL := fmt.Sprintf("%s/sites/%s/", d.publicBaseURL, pageID)
	return publicURL, nil
}
