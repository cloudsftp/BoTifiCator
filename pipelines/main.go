package main

import (
	"context"

	"dagger/bo-tifi-cator/internal/dagger"
)

const (
	GoVersion       = "1.26"
	GolangCiVersion = "2.12"
	AlpineVersion   = "3.24"

	GoBinaryTargetOS        = "linux"
	GoBinaryTargetArch      = "amd64"
	TargetContainerPlatform = "linux/amd64"

	serverPath  = "cmd/server"
	serviceName = "botificator-service"
)

type BoTifiCator struct{}

// Build the service and run extensive testing
func (b *BoTifiCator) BuildAndTestAll(
	ctx context.Context,
	// +defaultPath="/"
	source *dagger.Directory,
) error {
	if err := b.Check(ctx, source); err != nil {
		return err
	}

	if err := b.Test(ctx, source); err != nil {
		return err
	}

	if err := b.Lint(ctx, source); err != nil {
		return err
	}

	b.BuildImage(ctx, source)

	return nil
}

// Checks that the go code compiles
func (b *BoTifiCator) Check(
	ctx context.Context,
	// +defaultPath="/"
	source *dagger.Directory,
) error {
	return goBuilder().Vet(ctx, source)
}

// Runs a linter
func (b *BoTifiCator) Lint(
	ctx context.Context,
	// +defaultPath="/"
	source *dagger.Directory,
) error {
	return goBuilder().Lint(ctx, source)
}

// Builds the service executable
func (b *BoTifiCator) Build(
	// +defaultPath="/"
	source *dagger.Directory,
) *dagger.File {
	return goBuilder().Compile(source, serviceName, dagger.GoCompileOpts{
		Path: serverPath,
		Os:   GoBinaryTargetOS,
		Arch: GoBinaryTargetArch,
	})
}

// Runs unit tests
func (b *BoTifiCator) Test(
	ctx context.Context,
	// +defaultPath="/"
	source *dagger.Directory,
) error {
	return goBuilder().Test(ctx, source)
}
