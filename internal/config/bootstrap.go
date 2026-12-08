// SPDX-License-Identifier: GPL-3.0-only

package config

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/pelletier/go-toml/v2"
	"nacht/internal/localfile"
)

type Paths struct {
	Config, State, Cache, Logs, Audit string
}

type Startup struct {
	Settings Settings
	Paths    Paths
	Warnings []error
}

func pathFor(path string) (Paths, error) {
	dirs, err := Directory()
	if path == "" && err != nil {
		return Paths{}, err
	}
	if path == "" {
		path = filepath.Join(dirs, "config.toml")
	}
	state, cache := userStorage(runtime.GOOS, os.Getenv, os.UserHomeDir)
	p := Paths{Config: path, State: state, Cache: cache}
	if state != "" {
		p.Logs, p.Audit = filepath.Join(state, "logs"), filepath.Join(state, "audit.jsonl")
	}
	// Preserve the historical audit log when it already exists.
	if dirs != "" {
		legacy := filepath.Join(dirs, "audit.jsonl")
		if _, err := os.Stat(legacy); err == nil {
			p.Audit = legacy
		}
	}
	return p, nil
}

func userStorage(platform string, getenv func(string) string, home func() (string, error)) (state, cache string) {
	if platform == "windows" {
		if base := getenv("LOCALAPPDATA"); filepath.IsAbs(base) {
			base = filepath.Join(base, "nacht")
			return filepath.Join(base, "state"), filepath.Join(base, "cache")
		}
		if base := getenv("APPDATA"); filepath.IsAbs(base) {
			return filepath.Join(base, "nacht", "state"), filepath.Join(base, "nacht", "cache")
		}
		return "", ""
	}
	resolve := func(key string, fallback ...string) string {
		if base := getenv(key); filepath.IsAbs(base) {
			return filepath.Join(base, "nacht")
		}
		if base, err := home(); err == nil && filepath.IsAbs(base) {
			return filepath.Join(append([]string{base}, append(fallback, "nacht")...)...)
		}
		return ""
	}
	return resolve("XDG_STATE_HOME", ".local", "state"), resolve("XDG_CACHE_HOME", ".cache")
}

// Bootstrap initializes only per-user storage and retains usable preferences if persistence fails.
func Bootstrap(ctx context.Context, custom string) Startup {
	result := Startup{Settings: Defaults()}
	p, err := pathFor(custom)
	result.Paths = p
	if err != nil {
		result.Warnings = append(result.Warnings, err)
		return result
	}
	settings, loadErr := initialize(ctx, p.Config, custom == "")
	result.Settings = settings
	if loadErr != nil {
		result.Warnings = append(result.Warnings, loadErr)
	}
	for _, dir := range []string{p.State, p.Cache, p.Logs} {
		if ctx.Err() != nil {
			return result
		}
		if dir == "" {
			result.Warnings = append(result.Warnings, errors.New("user storage directory is unavailable"))
			break
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			result.Warnings = append(result.Warnings, fmt.Errorf("local storage: %w", err))
		}
	}
	return result
}

func initialize(ctx context.Context, path string, create bool) (Settings, error) {
	s := Defaults()
	if err := ctx.Err(); err != nil {
		return s, err
	}
	data, err := os.ReadFile(path)
	if err == nil {
		s, err = decode(path, data)
		if err != nil || s.SchemaVersion == SchemaVersion {
			return s, err
		}
	} else if !create || !errors.Is(err, os.ErrNotExist) {
		return s, err
	}
	if create {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return s, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	err = localfile.Locked(ctx, path+".lock", func() error {
		data, err := os.ReadFile(path)
		if create && errors.Is(err, os.ErrNotExist) {
			s = Defaults()
			body, encodeErr := toml.Marshal(s)
			if encodeErr != nil {
				return encodeErr
			}
			return localfile.Write(path, body, false)
		}
		if err != nil {
			return err
		}
		s, err = decode(path, data)
		if err != nil || s.SchemaVersion == SchemaVersion {
			return err
		}
		body, err := migrate(data)
		if err != nil {
			return err
		}
		if err = backup(path, data, s.SchemaVersion); err != nil {
			return err
		}
		if err = localfile.Write(path, body, true); err == nil {
			s.SchemaVersion = SchemaVersion
		}
		return err
	})
	if err != nil {
		err = fmt.Errorf("initialize %s: %w", path, err)
	}
	return s, err
}

func migrate(data []byte) ([]byte, error) {
	var doc map[string]any
	if err := toml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if _, explicit := doc["schema_version"]; !explicit {
		bom := []byte{0xef, 0xbb, 0xbf}
		header := []byte(fmt.Sprintf("schema_version = %d\n", SchemaVersion))
		if bytes.HasPrefix(data, bom) {
			return append(append(bom, header...), data[len(bom):]...), nil
		}
		return append(header, data...), nil
	}
	doc["schema_version"] = SchemaVersion
	return toml.Marshal(doc)
}

func SavePreference(ctx context.Context, path, capability, provider string) error {
	if path == "" {
		return errors.New("configuration path is unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return localfile.Locked(ctx, path+".lock", func() error {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		settings, err := decode(path, data)
		if err != nil {
			return err
		}
		var doc map[string]any
		if err := toml.Unmarshal(data, &doc); err != nil {
			return err
		}
		providers, _ := doc["providers"].(map[string]any)
		if providers == nil {
			providers = map[string]any{}
			doc["providers"] = providers
		}
		preferred, _ := providers["preferred"].(map[string]any)
		if preferred == nil {
			preferred = map[string]any{}
			providers["preferred"] = preferred
		}
		if provider == "" {
			delete(preferred, capability)
		} else {
			preferred[capability] = provider
		}
		if settings.SchemaVersion < SchemaVersion {
			if err := backup(path, data, settings.SchemaVersion); err != nil {
				return err
			}
		}
		doc["schema_version"] = SchemaVersion
		body, err := toml.Marshal(doc)
		if err != nil {
			return err
		}
		return localfile.Write(path, body, true)
	})
}

func backup(path string, data []byte, version int) error {
	err := localfile.Write(fmt.Sprintf("%s.v%d.bak", path, version), data, false)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	return err
}
