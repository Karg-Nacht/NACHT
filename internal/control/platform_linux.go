// SPDX-License-Identifier: GPL-3.0-only

package control

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	"github.com/shirou/gopsutil/v4/process"
	"golang.org/x/sys/unix"
	"nacht/internal/localexec"
)

type Native struct{}

func (Native) Permission() string {
	if os.Geteuid() == 0 {
		return "running as root"
	}
	return "standard user; service changes require running NACHT as root"
}

func systemctlPath() string {
	for _, path := range []string{"/usr/bin/systemctl", "/bin/systemctl"} {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path
		}
	}
	return ""
}

func (Native) ServiceCapability(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := os.Stat("/run/systemd/system"); err != nil || systemctlPath() == "" {
		return fmt.Errorf("%w: the systemd system manager or systemctl is unavailable", ErrUnsupported)
	}
	return nil
}

func (n Native) systemctl(ctx context.Context, args ...string) (string, error) {
	if err := n.ServiceCapability(ctx); err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, systemctlPath(), append([]string{"--system", "--no-pager", "--no-ask-password"}, args...)...)
	cmd.Env = []string{"LANG=C", "LC_ALL=C", "PATH=/usr/bin:/bin", "SYSTEMD_COLORS=0"}
	output, stderr, err := localexec.Output(cmd, 4<<20)
	if err == nil {
		return string(output), nil
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		message := strings.TrimSpace(string(stderr))
		lower := strings.ToLower(message)
		if strings.Contains(lower, "access denied") || strings.Contains(lower, "authentication") || strings.Contains(lower, "permission denied") {
			return "", fmt.Errorf("%w: %s", ErrPermission, message)
		}
		if message != "" {
			return "", errors.New(message)
		}
	}
	return "", err
}

func (n Native) Services(ctx context.Context) ([]Service, error) {
	files, filesErr := n.systemctl(ctx, "list-unit-files", "--type=service", "--no-legend", "--plain")
	if errors.Is(filesErr, ErrUnsupported) {
		return nil, filesErr
	}
	units, unitsErr := n.systemctl(ctx, "list-units", "--type=service", "--all", "--no-legend", "--plain", "--full")
	result := parseSystemdServices(files, units)
	return result, errors.Join(filesErr, unitsErr)
}

func parseSystemdServices(files, units string) []Service {
	index := map[string]Service{}
	for _, line := range strings.Split(files, "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && strings.HasSuffix(f[0], ".service") {
			index[f[0]] = Service{Name: f[0], DisplayName: f[0], Status: "not loaded", StartType: f[1]}
		}
	}
	for _, line := range strings.Split(units, "\n") {
		f := strings.Fields(line)
		if len(f) >= 4 && strings.HasSuffix(f[0], ".service") {
			s := index[f[0]]
			s.Name, s.Status = f[0], f[2]+" ("+f[3]+")"
			s.DisplayName = strings.Join(f[4:], " ")
			index[s.Name] = s
		}
	}
	result := make([]Service, 0, len(index))
	for _, s := range index {
		result = append(result, s)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

func systemdName(name string) (string, error) {
	if err := ValidateServiceName(name); err != nil {
		return "", err
	}
	if !strings.HasSuffix(name, ".service") {
		if strings.HasSuffix(name, ".socket") || strings.HasSuffix(name, ".target") || strings.HasSuffix(name, ".timer") {
			return "", errors.New("the target must be a service unit")
		}
		name += ".service"
	}
	if strings.ContainsAny(name, " \t\r\n") || strings.HasSuffix(name, "@.service") {
		return "", errors.New("enter the exact name of a service instance")
	}
	return name, nil
}

func (n Native) Service(ctx context.Context, name string) (Service, error) {
	name, err := systemdName(name)
	if err != nil {
		return Service{}, err
	}
	raw, err := n.systemctl(ctx, "show", "--property=Id,Description,LoadState,ActiveState,SubState,UnitFileState,MainPID", "--", name)
	if err != nil {
		return Service{}, err
	}
	props := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		if key, value, ok := strings.Cut(line, "="); ok {
			props[key] = value
		}
	}
	if props["Id"] == "" || props["LoadState"] == "not-found" {
		return Service{}, fmt.Errorf("service %q was not found", name)
	}
	pid, _ := strconv.ParseUint(props["MainPID"], 10, 32)
	return Service{Name: props["Id"], DisplayName: props["Description"], Status: props["ActiveState"] + " (" + props["SubState"] + ")", StartType: props["UnitFileState"], PID: uint32(pid)}, nil
}

func (n Native) Prepare(ctx context.Context, r Request) (Prepared, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if r.Kind == Terminate || r.Kind == Force {
		return prepareLinuxProcess(ctx, r)
	}
	service, err := n.Service(ctx, r.Service)
	if err != nil {
		return nil, err
	}
	if os.Geteuid() != 0 {
		return nil, fmt.Errorf("%w: start NACHT with root privileges to change system services", ErrPermission)
	}
	action := strings.TrimPrefix(string(r.Kind), "service.")
	return prepared{target: service.Name, run: func(ctx context.Context) error {
		_, err := n.systemctl(ctx, action, "--", service.Name)
		return err
	}}, nil
}

func prepareLinuxProcess(ctx context.Context, r Request) (Prepared, error) {
	pid := r.Process.PID
	if protectedProcess(r.Process) {
		return nil, ErrProtected
	}
	fd, err := unix.PidfdOpen(int(pid), 0)
	if err != nil {
		if errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EINVAL) {
			return nil, fmt.Errorf("%w: this kernel does not expose pidfd process handles", ErrUnsupported)
		}
		return nil, linuxProcessError(err)
	}
	close := func() { _ = unix.Close(fd) }
	status, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		close()
		return nil, linuxProcessError(err)
	}
	for _, line := range strings.Split(string(status), "\n") {
		if field, value, ok := strings.Cut(line, ":"); ok {
			if (field == "Kthread" && strings.TrimSpace(value) == "1") ||
				(field == "PPid" && strings.TrimSpace(value) == "2") {
				close()
				return nil, ErrProtected
			}
			if field == "Name" {
				current := r.Process
				current.Name = strings.TrimSpace(value)
				if protectedProcess(current) {
					close()
					return nil, ErrProtected
				}
			}
		}
	}
	p := &process.Process{Pid: pid}
	created, err := p.CreateTimeWithContext(ctx)
	if err != nil || r.Process.Started == nil || created != r.Process.Started.UnixMilli() {
		close()
		return nil, ErrIdentity
	}
	if err := unix.PidfdSendSignal(fd, 0, nil, 0); err != nil {
		close()
		return nil, linuxProcessError(err)
	}
	signal := unix.SIGTERM
	if r.Kind == Force {
		signal = unix.SIGKILL
	}
	return prepared{close: close, run: func(ctx context.Context) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		return linuxProcessError(unix.PidfdSendSignal(fd, signal, nil, 0))
	}}, nil
}

func linuxProcessError(err error) error {
	switch {
	case errors.Is(err, os.ErrPermission):
		return fmt.Errorf("%w: the current account cannot signal this process: %w", ErrPermission, err)
	case errors.Is(err, unix.ESRCH), errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("%w: the process has exited", ErrIdentity)
	default:
		return err
	}
}
