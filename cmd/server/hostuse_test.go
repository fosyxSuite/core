package main

import (
	"context"
	"testing"

	"fosyx-platform/platform"
)

func TestHostsInUseWithoutDatabaseHasNoApps(t *testing.T) {
	apps, err := hostsInUse(platform.Deps{})(context.Background(), 1)
	if err != nil || len(apps) != 0 {
		t.Fatalf("%v %v", apps, err)
	}
}
