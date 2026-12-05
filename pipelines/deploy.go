package main

import (
	"context"

	"dagger/bo-tifi-cator/internal/dagger"
)

// Publishes and deploys the service to the backend
func (b *BoTifiCator) PublishAndDeploy(
	ctx context.Context,
	// +defaultPath="/"
	source *dagger.Directory,
	actor string,
	token *dagger.Secret,
	host, user string,
	key *dagger.Secret,
) error {
	_, err := b.PublishImage(ctx, source, actor, token)
	if err != nil {
		return err
	}

	return b.Deploy(ctx, key, host, user)
}

// Publishes the image of the service to the github container registry
func (b *BoTifiCator) PublishImage(
	ctx context.Context,
	// +defaultPath="/"
	source *dagger.Directory,
	actor string,
	token *dagger.Secret,
) (string, error) {
	return b.
		BuildImage(ctx, source).
		WithRegistryAuth("ghcr.io", actor, token).
		Publish(ctx, "ghcr.io/cloudsftp/botificator-service:latest")
}

// Builds the image of the service
func (b *BoTifiCator) BuildImage(
	ctx context.Context,
	// +defaultPath="/"
	source *dagger.Directory,
) *dagger.Container {
	binary := b.Build(source)

	return goAlpine().ServiceContainer(binary, serviceName, dagger.AlpineServiceContainerOpts{
		Platform: TargetContainerPlatform,
	})
}

// Deploys the backend of the service
func (b *BoTifiCator) Deploy(
	ctx context.Context,
	key *dagger.Secret,
	host, user string,
) error {
	return dag.
		SSH(key, host, user).
		Run(ctx, "./deploy.sh")
}
