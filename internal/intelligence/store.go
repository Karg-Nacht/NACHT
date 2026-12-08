// SPDX-License-Identifier: GPL-3.0-only

package intelligence

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"nacht/internal/localfile"
)

type Store struct{ State string }

const maxBaselineBytes = 1 << 20

var errStateTooLarge = errors.New("intelligence state file exceeds its limit")

func (s Store) directory() (string, error) {
	if !filepath.IsAbs(s.State) {
		return "", errors.New("NACHT user state directory unavailable")
	}
	return filepath.Join(s.State, "intelligence"), nil
}

func (s Store) update(ctx context.Context, f func(string) error) error {
	dir, err := s.directory()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return localfile.Locked(ctx, filepath.Join(dir, ".update.lock"), func() error { return f(dir) })
}

func readBounded(path string, maxBytes int) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("invalid intelligence state file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, int64(maxBytes)+1))
	if len(data) > maxBytes {
		return nil, fmt.Errorf("%w (%d bytes)", errStateTooLarge, maxBytes)
	}
	return data, err
}

func writeJSON(path string, value any, limit int) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(data) > limit {
		return fmt.Errorf("intelligence file exceeds %d bytes", limit)
	}
	return localfile.Write(path, data, true)
}

func projectionKey(dir string) ([]byte, error) {
	path := filepath.Join(dir, "identity.key")
	data, err := readBounded(path, 32)
	if errors.Is(err, os.ErrNotExist) {
		data = make([]byte, 32)
		if _, err = rand.Read(data); err == nil {
			err = localfile.Write(path, data, false)
		}
	}
	if err == nil && len(data) != 32 {
		err = errors.New("invalid NACHT intelligence identity key")
	}
	return data, err
}

func readBaseline(dir string) (Baseline, bool, error) {
	path := filepath.Join(dir, "baseline.json")
	data, err := readBounded(path, maxBaselineBytes)
	fresh := Baseline{Version: BaselineVersion}
	if errors.Is(err, os.ErrNotExist) {
		return fresh, false, nil
	}
	if errors.Is(err, errStateTooLarge) {
		return fresh, true, nil
	}
	if err != nil {
		return fresh, false, err
	}
	var b Baseline
	if json.Unmarshal(data, &b) != nil || b.Version < 1 {
		return fresh, true, nil
	}
	if b.Version > BaselineVersion {
		return fresh, false, errors.New("baseline was written by a newer NACHT version")
	}
	if len(b.Series) > maxSeries {
		return fresh, true, nil
	}
	keys := map[string]bool{}
	for _, s := range b.Series {
		if !isHex(s.Key, 32) || keys[s.Key] || s.Last.IsZero() || len(s.Samples) > maxSamples || s.Streak < 0 || s.Streak > 3 ||
			s.DriftRun < 0 || s.DriftRun > 8 || s.Direction < -1 || s.Direction > 1 || s.DriftDirection < -1 || s.DriftDirection > 1 {
			return fresh, true, nil
		}
		keys[s.Key] = true
		var previous Sample
		for _, x := range s.Samples {
			if x.At.IsZero() || x.At.After(s.Last) || !previous.At.IsZero() && x.At.Sub(previous.At) < minInterval || x.Value < 0 {
				return fresh, true, nil
			}
			previous = x
		}
	}
	return b, false, nil
}

func (s Store) ResetBaseline(ctx context.Context) error {
	return s.update(ctx, func(dir string) error {
		_, _, err := readBaseline(dir)
		if err != nil {
			return err
		}
		return writeJSON(filepath.Join(dir, "baseline.json"), Baseline{Version: BaselineVersion}, maxBaselineBytes)
	})
}
