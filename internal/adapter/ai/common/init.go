package common

import (
	"context"
	"fmt"

	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	"github.com/POSIdev-community/aictl/internal/core/domain/version"
)

type Initializer interface {
	Matches(ver version.Version) bool
	Connect(ctx context.Context, base *BaseClient, cfg *config.Config) (ClientAi, error)
	ProbeVersion(ctx context.Context, base *BaseClient, cfg *config.Config) (ClientAi, version.Version, error)
}

type versionedInitializer interface {
	Initialize(ctx context.Context, cfg *config.Config) error
	GetVersion(ctx context.Context) (version.Version, error)
}

type VersionRangeInitializer struct {
	MinVersion version.Version
	MaxVersion version.Version
	NewClient  func(*BaseClient) ClientAi
}

func MatchesVersionRange(ver, min, max version.Version) bool {
	return !ver.Less(min) && ver.Less(max)
}

func (i VersionRangeInitializer) Matches(ver version.Version) bool {
	return MatchesVersionRange(ver, i.MinVersion, i.MaxVersion)
}

func (i VersionRangeInitializer) Connect(
	ctx context.Context,
	base *BaseClient,
	cfg *config.Config,
) (ClientAi, error) {
	client := i.NewClient(base)
	initializable, ok := client.(versionedInitializer)
	if !ok {
		return nil, fmt.Errorf("ai client does not support initialization")
	}

	if err := initializable.Initialize(ctx, cfg); err != nil {
		// Return the client so the adapter can sign out a session created before the failure.
		return client, err
	}

	return client, nil
}

func (i VersionRangeInitializer) ProbeVersion(
	ctx context.Context,
	base *BaseClient,
	cfg *config.Config,
) (ClientAi, version.Version, error) {
	client, err := i.Connect(ctx, base, cfg)
	if err != nil {
		return client, version.Version{}, err
	}

	initializable, ok := client.(versionedInitializer)
	if !ok {
		return client, version.Version{}, fmt.Errorf("ai client does not support version probe")
	}

	ver, err := initializable.GetVersion(ctx)
	if err != nil {
		return client, version.Version{}, err
	}

	return client, ver, nil
}
