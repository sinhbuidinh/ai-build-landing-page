package deployer

import "context"

// DeployAssets contains all static files to publish for a page.
type DeployAssets struct {
	HTML string
}

// Deployer publishes page assets to a hosting target and returns a public URL.
type Deployer interface {
	Deploy(ctx context.Context, pageID string, assets DeployAssets) (publicURL string, err error)
}
