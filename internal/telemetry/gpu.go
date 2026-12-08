// SPDX-License-Identifier: GPL-3.0-only

package telemetry

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"nacht/internal/localexec"
)

const gpuFields = "uuid,name,driver_version,utilization.gpu,memory.total,memory.used,memory.free,temperature.gpu,fan.speed,power.draw,clocks.current.graphics,clocks.current.memory"

type Nvidia struct{}

func nvidiaPath() string {
	for _, path := range nvidiaPaths() {
		if !filepath.IsAbs(path) {
			continue
		}
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path
		}
	}
	return ""
}

func (n *Nvidia) Capability() Capability {
	if nvidiaPath() == "" {
		return Capability{Source: "nvidia-smi", Err: errors.New("nvidia-smi was not found in standard driver locations")}
	}
	return Capability{Source: "nvidia-smi", Metrics: strings.Split(gpuFields, ",")}
}

func (n *Nvidia) GPUs(ctx context.Context) ([]GPU, error) {
	path := nvidiaPath()
	if path == "" {
		return nil, n.Capability().Err
	}
	return queryNvidia(ctx, path)
}

func queryNvidia(ctx context.Context, path string) ([]GPU, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("nvidia-smi requires an absolute path")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--query-gpu="+gpuFields, "--format=csv,noheader,nounits")
	quietCommand(cmd)
	output, _, err := localexec.Output(cmd, 128<<10)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("nvidia-smi query: %w", err)
	}
	return parseNvidia(time.Now(), strings.NewReader(string(output)))
}

func parseNvidia(at time.Time, input io.Reader) ([]GPU, error) {
	parser := csv.NewReader(input)
	parser.TrimLeadingSpace = true
	parser.FieldsPerRecord = 12
	result := []GPU{}
	var issues []error
	for {
		row, err := parser.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			issues = append(issues, err)
			var malformed *csv.ParseError
			if !errors.As(err, &malformed) {
				break
			}
			continue
		}
		for index := range row {
			row[index] = strings.TrimSpace(row[index])
		}
		measure := func(index int, name, unit string) Number {
			value, err := strconv.ParseFloat(row[index], 64)
			if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
				return Missing[float64](at, name, unit, "nvidia-smi", nil)
			}
			return Reading(at, name, unit, "nvidia-smi", value)
		}
		bytes := func(index int, name string) Bytes {
			value, err := strconv.ParseUint(row[index], 10, 44)
			if err != nil {
				return Missing[uint64](at, name, "bytes", "nvidia-smi", nil)
			}
			return Reading(at, name, "bytes", "nvidia-smi", value<<20)
		}
		result = append(result, GPU{
			ID: row[0], Manufacturer: "NVIDIA", Model: row[1], Driver: row[2],
			Usage: measure(3, "gpu.usage", "%"), VRAMTotal: bytes(4, "gpu.vram.total"),
			VRAMUsed: bytes(5, "gpu.vram.used"), VRAMFree: bytes(6, "gpu.vram.available"),
			Temperature: measure(7, "gpu.temperature", "°C"), Fan: measure(8, "gpu.fan", "%"),
			Power: measure(9, "gpu.power", "W"), CoreClock: measure(10, "gpu.clock.core", "MHz"),
			MemoryClock: measure(11, "gpu.clock.memory", "MHz"),
		})
	}
	if len(result) == 0 {
		issues = append(issues, errors.New("nvidia-smi returned no GPU records"))
	}
	return result, errors.Join(issues...)
}
