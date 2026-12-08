// SPDX-License-Identifier: GPL-3.0-only

package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"nacht/internal/control"
	"nacht/internal/localfile"
)

const auditLimit = 4 << 20
const diagnosticLimit = 1 << 20

type Log struct {
	Path string
	Err  error
}

func (l Log) Initialize() error {
	if l.Err != nil {
		return l.Err
	}
	return initialize(l.Path)
}

func initialize(path string) error {
	if path == "" {
		return errors.New("user log path is unavailable")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
	if err != nil {
		return err
	}
	return file.Close()
}

func (l Log) Record(event control.Event) error {
	if l.Err != nil {
		return l.Err
	}
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	if err := l.Initialize(); err != nil {
		return fmt.Errorf("open audit log: %w", err)
	}
	return appendLine(l.Path, append(data, '\n'), auditLimit, true)
}

func appendLine(path string, data []byte, limit int64, durable bool) error {
	if int64(len(data)) > limit {
		return errors.New("log record exceeds its limit")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	return localfile.Locked(ctx, path+".lock", func() error {
		info, err := os.Stat(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if info != nil && info.Size()+int64(len(data)) > limit {
			if err := os.Rename(path, path+".1"); err != nil {
				return fmt.Errorf("rotate log: %w", err)
			}
		}
		file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
		if err != nil {
			return err
		}
		_, writeErr := file.Write(data)
		if durable {
			writeErr = errors.Join(writeErr, file.Sync())
		}
		return errors.Join(writeErr, file.Close())
	})
}

// Diagnostics is an asynchronous, bounded sink. Operation audit uses Log instead.
type Diagnostics struct {
	queue  chan []byte
	done   chan struct{}
	mu     sync.RWMutex
	closed bool
}

func OpenDiagnostics(dir string) (*Diagnostics, error) {
	if dir == "" {
		return nil, errors.New("diagnostic log directory is unavailable")
	}
	path := filepath.Join(dir, "diagnostics.jsonl")
	if err := initialize(path); err != nil {
		return nil, err
	}
	d := &Diagnostics{queue: make(chan []byte, 32), done: make(chan struct{})}
	go func() {
		defer close(d.done)
		for data := range d.queue {
			_ = appendLine(path, data, diagnosticLimit, false)
		}
	}()
	return d, nil
}

func (d *Diagnostics) Write(data []byte) (int, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if !d.closed && len(data) <= 16<<10 {
		select {
		case d.queue <- append([]byte(nil), data...):
		default:
		}
	}
	return len(data), nil
}

func (d *Diagnostics) Close() {
	d.mu.Lock()
	if !d.closed {
		d.closed = true
		close(d.queue)
	}
	d.mu.Unlock()
	select {
	case <-d.done:
	case <-time.After(750 * time.Millisecond):
	}
}
