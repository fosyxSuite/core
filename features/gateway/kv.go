package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"sync"

	"fosyx-platform/platform"
)

var errNoKV = errors.New("gateway: key-value store (Redis) is not configured")

// appsMu serialiseert lezen-wijzigen-schrijven van de applijst binnen dit proces.
var appsMu sync.Mutex

// DecodeApps zet de JSON uit Redis om naar een lijst; leeg of "null" geeft een lege, niet-nil slice.
func DecodeApps(raw string) ([]App, error) {
	apps := []App{}
	if raw == "" {
		return apps, nil
	}
	if err := json.Unmarshal([]byte(raw), &apps); err != nil {
		return nil, err
	}
	if apps == nil {
		apps = []App{}
	}
	return apps, nil
}

// LoadApps leest de lijst uit sleutel gateway:apps; een ontbrekende sleutel is een lege lijst.
func LoadApps(ctx context.Context, kv platform.KeyValueStore) ([]App, error) {
	if kv == nil {
		return nil, errNoKV
	}
	raw, err := kv.Get(ctx, AppsKey)
	if errors.Is(err, platform.ErrKeyNotFound) {
		return []App{}, nil
	}
	if err != nil {
		return nil, err
	}
	return DecodeApps(raw)
}

// SaveApps bewaart de lijst als JSON onder gateway:apps (zonder vervaltijd).
func SaveApps(ctx context.Context, kv platform.KeyValueStore, apps []App) error {
	if kv == nil {
		return errNoKV
	}
	if apps == nil {
		apps = []App{}
	}
	b, err := json.Marshal(apps)
	if err != nil {
		return err
	}
	return kv.Set(ctx, AppsKey, string(b), 0)
}

// UpdateApps laadt de lijst, past fn toe en slaat het resultaat op. Een fout van fn bewaart niets.
func UpdateApps(ctx context.Context, kv platform.KeyValueStore, fn func([]App) ([]App, error)) error {
	appsMu.Lock()
	defer appsMu.Unlock()
	apps, err := LoadApps(ctx, kv)
	if err != nil {
		return err
	}
	next, err := fn(apps)
	if err != nil {
		return err
	}
	return SaveApps(ctx, kv, next)
}
