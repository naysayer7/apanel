// Package systemd lists and controls systemd services and reads their logs, through
// systemctl and journalctl with machine-readable output.
package systemd

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Scope selects the service manager: "system", or "user" for the user the panel runs as.
type Scope string

const (
	ScopeSystem Scope = "system"
	ScopeUser   Scope = "user"
)

var (
	ErrInvalidUnit   = errors.New("invalid unit name")
	ErrInvalidScope  = errors.New("invalid scope")
	ErrInvalidAction = errors.New("invalid action")
)

const commandTimeout = 30 * time.Second

func ParseScope(s string) (Scope, error) {
	switch Scope(s) {
	case "", ScopeSystem:
		return ScopeSystem, nil
	case ScopeUser:
		return ScopeUser, nil
	}
	return "", fmt.Errorf("%q: %w", s, ErrInvalidScope)
}

func (s Scope) args() []string {
	if s == ScopeUser {
		return []string{"--user"}
	}
	return nil
}

// Unit names: letters, digits and :-_.\@ (escaped paths, template instances), see systemd.unit(5).
// It can't start with "-", so it is never taken for an option.
var unitName = regexp.MustCompile(`^[A-Za-z0-9:_.\\@][A-Za-z0-9:_.\\@-]{0,254}\.service$`)

func ValidateUnit(name string) error {
	if !unitName.MatchString(name) {
		return fmt.Errorf("%q: %w", name, ErrInvalidUnit)
	}
	return nil
}

// run runs a systemd tool and returns its standard output. The error carries its message.
func run(ctx context.Context, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	// Plain output: no pager, no colors, no localized messages
	cmd.Env = append(os.Environ(), "SYSTEMD_PAGER=", "SYSTEMD_COLORS=0", "LC_ALL=C.UTF-8", "TZ=UTC")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return out, errors.New(msg)
	}
	return out, nil
}

func systemctl(ctx context.Context, scope Scope, args ...string) ([]byte, error) {
	return run(ctx, "systemctl", append(append(scope.args(), "--no-pager"), args...)...)
}

type Unit struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// "loaded", "not-found", "masked"... or "not-loaded" for unit files systemd hasn't loaded
	Load string `json:"load"`
	// "active", "inactive", "failed", "activating", "deactivating", "reloading"
	Active string `json:"active"`
	// Type specific: "running", "exited", "dead"...
	Sub string `json:"sub"`
	// The unit the panel itself runs in: stopping it stops the panel
	Self bool `json:"self,omitempty"`
}

// ListServices lists the loaded services and the installed ones systemd hasn't loaded (usually
// disabled), with their runtime state. It is fast enough to poll: the startup states, which
// take systemd much longer to work out, come from UnitFileStates. Templates (name@.service)
// are left out, their instances are listed.
func ListServices(ctx context.Context, scope Scope) ([]Unit, error) {
	out, err := systemctl(ctx, scope, "list-units", "--all", "--type=service", "--output=json", "--no-legend", "--plain", "--full")
	if err != nil {
		return nil, err
	}
	loaded, err := parseLoadedUnits(out)
	if err != nil {
		return nil, fmt.Errorf("parsing systemctl list-units: %w", err)
	}
	installed, err := installedServices(ctx, scope)
	if err != nil {
		return nil, err
	}

	selfScope, selfUnit := SelfUnit()
	units := make(map[string]Unit, len(loaded)+len(installed))
	for _, name := range installed {
		units[name] = Unit{Name: name, Load: "not-loaded", Active: "inactive", Sub: "dead"}
	}
	for _, l := range loaded {
		units[l.Unit] = Unit{Name: l.Unit, Description: l.Description, Load: l.Load, Active: l.Active, Sub: l.Sub}
	}

	list := make([]Unit, 0, len(units))
	for _, u := range units {
		u.Self = scope == selfScope && u.Name == selfUnit
		list = append(list, u)
	}
	slices.SortFunc(list, func(a, b Unit) int { return strings.Compare(a.Name, b.Name) })
	return list, nil
}

type loadedUnit struct {
	Unit, Load, Active, Sub, Description string
}

// systemd 237 accepts --output=json but prints the table. Requesting plain,
// untruncated rows without a legend lets us handle both formats in one call.
func parseLoadedUnits(out []byte) ([]loadedUnit, error) {
	var units []loadedUnit
	out = bytes.TrimSpace(out)
	if bytes.HasPrefix(out, []byte("[")) {
		err := json.Unmarshal(out, &units)
		return units, err
	}
	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) < 4 || !strings.HasSuffix(fields[0], ".service") {
			return nil, fmt.Errorf("unexpected service row: %q", line)
		}
		units = append(units, loadedUnit{
			Unit: fields[0], Load: fields[1], Active: fields[2], Sub: fields[3],
			Description: strings.Join(fields[4:], " "),
		})
	}
	return units, nil
}

// installedServices lists the service files in the manager's unit folders (its UnitPath). It
// finds the same services as systemctl list-unit-files, in milliseconds instead of a second:
// it only reads names, without working out whether each one is enabled.
func installedServices(ctx context.Context, scope Scope) ([]string, error) {
	out, err := systemctl(ctx, scope, "show", "--property=UnitPath", "--value")
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	var names []string
	for _, dir := range strings.Fields(string(out)) {
		// Most folders exist only on some systems
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if !strings.HasSuffix(name, ".service") || strings.HasSuffix(name, "@.service") || seen[name] {
				continue
			}
			seen[name] = true
			names = append(names, name)
		}
	}
	return names, nil
}

// UnitFileStates returns the startup state of every installed service: "enabled", "disabled",
// "static", "masked", "indirect"... systemd takes most of a second for it on a desktop,
// as it resolves the install symlinks of every unit file.
//
// It asks systemd over D-Bus with busctl, like systemctl does, but without systemctl's
// vendor preset column, which costs as much again and isn't shown in the list.
func UnitFileStates(ctx context.Context, scope Scope) (map[string]string, error) {
	args := append(scope.args(), "call", "--json=short",
		"org.freedesktop.systemd1", "/org/freedesktop/systemd1", "org.freedesktop.systemd1.Manager",
		"ListUnitFilesByPatterns", "asas", "0", "1", "*.service")
	out, err := run(ctx, "busctl", args...)
	if err != nil && strings.Contains(err.Error(), "unrecognized option '--json=short'") {
		// Older busctl has no JSON output. systemctl has the same first two
		// columns with or without the optional vendor preset column.
		out, err = systemctl(ctx, scope, "list-unit-files", "--type=service", "--no-legend", "--full")
		if err != nil {
			return nil, err
		}
		return parseUnitFileTable(out)
	}
	if err != nil {
		return nil, err
	}
	return parseUnitFiles(out)
}

func parseUnitFileTable(out []byte) (map[string]string, error) {
	states := make(map[string]string)
	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) < 2 || !strings.HasSuffix(fields[0], ".service") {
			return nil, fmt.Errorf("unexpected unit file row: %q", line)
		}
		if !strings.HasSuffix(fields[0], "@.service") {
			states[fields[0]] = fields[1]
		}
	}
	return states, nil
}

// parseUnitFiles reads the a(ss) answer of ListUnitFilesByPatterns: pairs of path and state.
func parseUnitFiles(out []byte) (map[string]string, error) {
	var answer struct {
		Data [][][2]string `json:"data"`
	}
	if err := json.Unmarshal(out, &answer); err != nil {
		return nil, fmt.Errorf("parsing ListUnitFilesByPatterns: %w", err)
	}
	states := make(map[string]string)
	if len(answer.Data) == 0 {
		return states, nil
	}
	for _, file := range answer.Data[0] {
		name := filepath.Base(file[0])
		if !strings.HasSuffix(name, "@.service") {
			states[name] = file[1]
		}
	}
	return states, nil
}

// SelfUnit returns the service the panel runs in, from its cgroup, or "" if it isn't one.
func SelfUnit() (Scope, string) {
	data, err := os.ReadFile("/proc/self/cgroup")
	if err != nil {
		return "", ""
	}
	return parseCgroup(string(data))
}

// parseCgroup reads a cgroup v2 path like "0::/system.slice/apanel.service" or
// "0::/user.slice/user-1000.slice/user@1000.service/app.slice/apanel.service".
func parseCgroup(data string) (Scope, string) {
	for _, line := range strings.Split(strings.TrimSpace(data), "\n") {
		path, ok := strings.CutPrefix(line, "0::")
		if !ok {
			continue
		}
		parts := strings.Split(path, "/")
		last := parts[len(parts)-1]
		if !strings.HasSuffix(last, ".service") {
			return "", ""
		}
		// Inside a user manager, units are user units
		if slices.ContainsFunc(parts[:len(parts)-1], func(p string) bool { return strings.HasPrefix(p, "user@") }) {
			return ScopeUser, last
		}
		return ScopeSystem, last
	}
	return "", ""
}

// Properties read for the details, see systemd.exec(5) and systemd.service(5)
var detailProperties = []string{
	"Id", "Description", "LoadState", "ActiveState", "SubState", "UnitFileState", "UnitFilePreset",
	"FragmentPath", "DropInPaths", "Documentation", "Type", "Result", "Restart", "NRestarts",
	"MainPID", "ExecMainStatus", "User", "Group", "WorkingDirectory",
	"ActiveEnterTimestamp", "InactiveEnterTimestamp", "StateChangeTimestamp",
	"MemoryCurrent", "CPUUsageNSec", "TasksCurrent", "CanStart", "CanStop", "CanReload",
	"Requires", "Wants", "After", "Before", "WantedBy", "RequiredBy", "TriggeredBy",
}

type Details struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	Load          string `json:"load"`
	Active        string `json:"active"`
	Sub           string `json:"sub"`
	UnitFileState string `json:"unitFileState,omitempty"`
	Preset        string `json:"preset,omitempty"`
	// "simple", "forking", "oneshot", "notify"...
	Type string `json:"type,omitempty"`
	// Result of the last run: "success", "exit-code", "signal", "timeout"...
	Result     string `json:"result,omitempty"`
	ExitStatus int    `json:"exitStatus"`
	Restart    string `json:"restart,omitempty"`
	Restarts   int    `json:"restarts"`
	MainPID    int    `json:"mainPid"`
	User       string `json:"user,omitempty"`
	Group      string `json:"group,omitempty"`
	WorkingDir string `json:"workingDirectory,omitempty"`
	// Unix timestamps in seconds, 0 when it never happened
	ActiveSince   int64 `json:"activeSince"`
	InactiveSince int64 `json:"inactiveSince"`
	StateChanged  int64 `json:"stateChanged"`
	// Absent when not tracked (accounting off, or the service isn't running)
	Memory   *uint64 `json:"memory,omitempty"`
	CPUNanos *uint64 `json:"cpuNanos,omitempty"`
	Tasks    *uint64 `json:"tasks,omitempty"`

	FragmentPath  string   `json:"fragmentPath,omitempty"`
	DropInPaths   []string `json:"dropInPaths"`
	Documentation []string `json:"documentation"`
	CanStart      bool     `json:"canStart"`
	CanStop       bool     `json:"canStop"`
	CanReload     bool     `json:"canReload"`

	Requires    []string `json:"requires"`
	Wants       []string `json:"wants"`
	After       []string `json:"after"`
	Before      []string `json:"before"`
	WantedBy    []string `json:"wantedBy"`
	RequiredBy  []string `json:"requiredBy"`
	TriggeredBy []string `json:"triggeredBy"`

	// Unit file with its drop-ins, as systemctl cat shows them
	File string `json:"file,omitempty"`
	Self bool   `json:"self,omitempty"`
}

func GetDetails(ctx context.Context, scope Scope, name string) (Details, error) {
	if err := ValidateUnit(name); err != nil {
		return Details{}, err
	}
	properties := strings.Join(detailProperties, ",")
	out, err := systemctl(ctx, scope, "show", "--timestamp=unix", "-p", properties, "--", name)
	if err != nil && strings.Contains(err.Error(), "unrecognized option '--timestamp=unix'") {
		out, err = systemctl(ctx, scope, "show", "-p", properties, "--", name)
	}
	if err != nil {
		return Details{}, err
	}
	d := parseShow(out)
	// Not installed and not loaded: systemctl show still answers, with LoadState=not-found
	if d.Load == "not-found" && d.FragmentPath == "" {
		return d, fmt.Errorf("%s: unit not found", name)
	}
	// Units without a file (transient, generated) have nothing to show
	if file, err := systemctl(ctx, scope, "cat", "--", name); err == nil {
		d.File = string(file)
	}
	selfScope, selfUnit := SelfUnit()
	d.Self = scope == selfScope && name == selfUnit
	return d, nil
}

// parseShow parses the key=value lines of systemctl show.
func parseShow(out []byte) Details {
	props := make(map[string]string)
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		if key, value, ok := strings.Cut(scanner.Text(), "="); ok {
			props[key] = value
		}
	}
	list := func(key string) []string {
		fields := strings.Fields(props[key])
		if fields == nil {
			return []string{}
		}
		return fields
	}
	number := func(key string) int {
		n, _ := strconv.Atoi(props[key])
		return n
	}
	// "@1794043614" with --timestamp=unix, empty when it never happened
	timestamp := func(key string) int64 {
		value := props[key]
		if value == "" {
			return 0
		}
		if n, err := strconv.ParseInt(strings.TrimPrefix(value, "@"), 10, 64); err == nil {
			return n
		}
		// Without --timestamp=unix, run pins the locale and time zone.
		if t, err := time.Parse("Mon 2006-01-02 15:04:05 UTC", value); err == nil {
			return t.Unix()
		}
		return 0
	}
	// "[not set]" or the maximum uint64 when not tracked
	optional := func(key string) *uint64 {
		n, err := strconv.ParseUint(props[key], 10, 64)
		if err != nil || n == ^uint64(0) {
			return nil
		}
		return &n
	}
	docs := []string{}
	for _, d := range list("Documentation") {
		docs = append(docs, strings.Trim(d, `"`))
	}

	return Details{
		Name:          props["Id"],
		Description:   props["Description"],
		Load:          props["LoadState"],
		Active:        props["ActiveState"],
		Sub:           props["SubState"],
		UnitFileState: props["UnitFileState"],
		Preset:        props["UnitFilePreset"],
		Type:          props["Type"],
		Result:        props["Result"],
		ExitStatus:    number("ExecMainStatus"),
		Restart:       props["Restart"],
		Restarts:      number("NRestarts"),
		MainPID:       number("MainPID"),
		User:          props["User"],
		Group:         props["Group"],
		WorkingDir:    props["WorkingDirectory"],
		ActiveSince:   timestamp("ActiveEnterTimestamp"),
		InactiveSince: timestamp("InactiveEnterTimestamp"),
		StateChanged:  timestamp("StateChangeTimestamp"),
		Memory:        optional("MemoryCurrent"),
		CPUNanos:      optional("CPUUsageNSec"),
		Tasks:         optional("TasksCurrent"),
		FragmentPath:  props["FragmentPath"],
		DropInPaths:   list("DropInPaths"),
		Documentation: docs,
		CanStart:      props["CanStart"] == "yes",
		CanStop:       props["CanStop"] == "yes",
		CanReload:     props["CanReload"] == "yes",
		Requires:      list("Requires"),
		Wants:         list("Wants"),
		After:         list("After"),
		Before:        list("Before"),
		WantedBy:      list("WantedBy"),
		RequiredBy:    list("RequiredBy"),
		TriggeredBy:   list("TriggeredBy"),
	}
}

var actions = map[string]bool{
	"start": true, "stop": true, "restart": true, "reload": true, "enable": true, "disable": true,
}

// Action runs "start", "stop", "restart", "reload", "enable" or "disable" on a service.
// It never asks for a password: without the permission, it fails at once.
func Action(ctx context.Context, scope Scope, action, name string) error {
	if !actions[action] {
		return fmt.Errorf("%q: %w", action, ErrInvalidAction)
	}
	if err := ValidateUnit(name); err != nil {
		return err
	}
	_, err := systemctl(ctx, scope, "--no-ask-password", action, "--", name)
	return err
}
