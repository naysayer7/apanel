package systemd

import (
	"context"
	"errors"
	"maps"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestValidateUnit(t *testing.T) {
	for _, name := range []string{"sshd.service", "getty@tty1.service", "dbus-:1.2-org.freedesktop.portal.IBus@0.service", `systemd-fsck@dev-disk-by\x2duuid.service`} {
		if err := ValidateUnit(name); err != nil {
			t.Errorf("%q: %v", name, err)
		}
	}
	for _, name := range []string{"", "--now.service", "-x.service", "sshd", "sshd.socket", "a b.service", "a;rm.service", "../x.service"} {
		if err := ValidateUnit(name); !errors.Is(err, ErrInvalidUnit) {
			t.Errorf("%q: expected an error, got %v", name, err)
		}
	}
}

func TestParseScope(t *testing.T) {
	if s, err := ParseScope(""); err != nil || s != ScopeSystem {
		t.Errorf("default: %v %v", s, err)
	}
	if s, err := ParseScope("user"); err != nil || s != ScopeUser {
		t.Errorf("user: %v %v", s, err)
	}
	if _, err := ParseScope("root"); !errors.Is(err, ErrInvalidScope) {
		t.Errorf("root: %v", err)
	}
}

func TestParseCgroup(t *testing.T) {
	tests := []struct {
		cgroup string
		scope  Scope
		unit   string
	}{
		{"0::/system.slice/apanel.service\n", ScopeSystem, "apanel.service"},
		{"0::/user.slice/user-1000.slice/user@1000.service/app.slice/apanel.service\n", ScopeUser, "apanel.service"},
		{"0::/user.slice/user-1000.slice/user@1000.service/app.slice/app-code-1.scope\n", "", ""},
		{"0::/init.scope\n", "", ""},
	}
	for _, tt := range tests {
		if scope, unit := parseCgroup(tt.cgroup); scope != tt.scope || unit != tt.unit {
			t.Errorf("%q: got %q %q", tt.cgroup, scope, unit)
		}
	}
}

func TestParseLoadedUnits(t *testing.T) {
	want := []loadedUnit{
		{"dbus.service", "loaded", "active", "running", "D-Bus System Message Bus"},
		{"broken.service", "loaded", "failed", "failed", "Failed service"},
	}
	for _, out := range []string{
		"dbus.service   loaded  active  running D-Bus System Message Bus   \nbroken.service loaded failed failed Failed service\n",
		`[{"unit":"dbus.service","load":"loaded","active":"active","sub":"running","description":"D-Bus System Message Bus"},
		  {"unit":"broken.service","load":"loaded","active":"failed","sub":"failed","description":"Failed service"}]`,
	} {
		got, err := parseLoadedUnits([]byte(out))
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("parsed units: %+v, %v", got, err)
		}
	}
	for _, out := range []string{"[invalid", "UNIT LOAD ACTIVE SUB DESCRIPTION", "partial.service loaded"} {
		if _, err := parseLoadedUnits([]byte(out)); err == nil {
			t.Errorf("unexpected success parsing %q", out)
		}
	}
}

func TestParseUnitFileTable(t *testing.T) {
	got, err := parseUnitFileTable([]byte("dbus.service   static   \ngetty@.service enabled\napp.service disabled enabled\n"))
	want := map[string]string{"dbus.service": "static", "app.service": "disabled"}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("parsed unit files: %v, %v", got, err)
	}
	if _, err := parseUnitFileTable([]byte("incomplete.service")); err == nil {
		t.Error("accepted a row without a state")
	}
}

func TestParseShowLegacyTimestamp(t *testing.T) {
	d := parseShow([]byte("ActiveEnterTimestamp=Thu 2026-12-31 23:29:31 UTC\nInactiveEnterTimestamp=\n"))
	if d.ActiveSince != 1798759771 || d.InactiveSince != 0 {
		t.Errorf("unexpected timestamps: %d, %d", d.ActiveSince, d.InactiveSince)
	}
}

func TestParseShow(t *testing.T) {
	d := parseShow([]byte(`Id=NetworkManager.service
Description=Network Manager
LoadState=loaded
ActiveState=active
SubState=running
UnitFileState=enabled
MainPID=843
ActiveEnterTimestamp=@1794043614
InactiveEnterTimestamp=
MemoryCurrent=16334848
CPUUsageNSec=[not set]
TasksCurrent=18446744073709551615
Documentation="man:NetworkManager(8)" "https://networkmanager.dev"
DropInPaths=/usr/lib/systemd/system/service.d/10-timeout-abort.conf
After=network-pre.target dbus.service
WantedBy=
CanReload=yes
`))
	if d.Name != "NetworkManager.service" || d.Active != "active" || d.MainPID != 843 || d.ActiveSince != 1794043614 || d.InactiveSince != 0 {
		t.Errorf("%+v", d)
	}
	if d.Memory == nil || *d.Memory != 16334848 || d.CPUNanos != nil || d.Tasks != nil {
		t.Errorf("not tracked values must be absent: memory %v cpu %v tasks %v", d.Memory, d.CPUNanos, d.Tasks)
	}
	if !slices.Equal(d.Documentation, []string{"man:NetworkManager(8)", "https://networkmanager.dev"}) ||
		!slices.Equal(d.After, []string{"network-pre.target", "dbus.service"}) || d.WantedBy == nil || len(d.WantedBy) != 0 {
		t.Errorf("lists: %q %q %q", d.Documentation, d.After, d.WantedBy)
	}
	if !d.CanReload || d.CanStart {
		t.Errorf("flags: %+v", d)
	}
}

func TestParseEntry(t *testing.T) {
	e, err := parseEntry([]byte(`{"__CURSOR":"s=1;i=2","__REALTIME_TIMESTAMP":"1794064681576575","PRIORITY":"3","_PID":"843","SYSLOG_IDENTIFIER":"NetworkManager","MESSAGE":"device activated"}`))
	if err != nil || e.Time != 1794064681576575 || e.Priority != 3 || e.PID != 843 || e.Identifier != "NetworkManager" || e.Message != "device activated" {
		t.Errorf("%+v %v", e, err)
	}
	// Not UTF-8: an array of bytes
	e, _ = parseEntry([]byte(`{"__CURSOR":"c","MESSAGE":[104,105,255],"_COMM":"app"}`))
	if e.Message != "hi�" || e.Identifier != "app" || e.Priority != 6 {
		t.Errorf("bytes: %+v", e)
	}
	e, _ = parseEntry([]byte(`{"__CURSOR":"c","MESSAGE":null}`))
	if e.Message == "" {
		t.Error("a null message should say why")
	}
	if _, err := parseEntry([]byte(`{"MESSAGE":"no cursor"}`)); err == nil {
		t.Error("entries need a cursor to be followed")
	}
}

func TestActionValidation(t *testing.T) {
	ctx := context.Background()
	if err := Action(ctx, ScopeSystem, "mask", "sshd.service"); !errors.Is(err, ErrInvalidAction) {
		t.Errorf("mask: %v", err)
	}
	if err := Action(ctx, ScopeSystem, "start", "--force.service"); !errors.Is(err, ErrInvalidUnit) {
		t.Errorf("option as name: %v", err)
	}
	if _, err := journalArgs(ScopeSystem, "sshd.service", 8); err == nil {
		t.Error("priority 8 is out of range")
	}
	args, _ := journalArgs(ScopeUser, "app.service", 4)
	if !slices.Contains(args, "--user-unit=app.service") || !slices.Contains(args, "--priority=4") {
		t.Errorf("user args: %v", args)
	}
}

func TestParseUnitFiles(t *testing.T) {
	states, err := parseUnitFiles([]byte(`{"type":"a(ss)","data":[[["/usr/lib/systemd/system/sshd.service","disabled"],["/etc/systemd/system/app.service","enabled"],["/usr/lib/systemd/system/getty@.service","enabled"]]]}`))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"sshd.service": "disabled", "app.service": "enabled"}
	if len(states) != len(want) || states["sshd.service"] != "disabled" || states["app.service"] != "enabled" {
		t.Errorf("got %v, want %v (templates left out)", states, want)
	}
}

// Compares the fast list and the D-Bus states with systemctl list-unit-files on the machine
// running the tests, read-only: they must find the same services and states.
func TestServicesMatchSystemctl(t *testing.T) {
	if _, err := exec.LookPath("systemctl"); err != nil {
		t.Skip("no systemd")
	}
	ctx := context.Background()
	for _, scope := range []Scope{ScopeSystem, ScopeUser} {
		if _, err := systemctl(ctx, scope, "show", "-p", "Version"); err != nil {
			t.Logf("%s: systemd not usable here: %v", scope, err)
			continue
		}
		units, err := ListServices(ctx, scope)
		if err != nil {
			t.Fatalf("%s: %v", scope, err)
		}
		states, err := UnitFileStates(ctx, scope)
		if err != nil {
			t.Fatalf("%s: %v", scope, err)
		}
		out, err := systemctl(ctx, scope, "list-unit-files", "--type=service", "--no-legend", "--full")
		if err != nil {
			t.Fatal(err)
		}
		listed := make(map[string]bool)
		for _, u := range units {
			listed[u.Name] = true
		}
		checked := 0
		for line := range strings.Lines(string(out)) {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				t.Fatalf("unexpected unit file: %q", line)
			}
			name, state := fields[0], fields[1]
			if strings.HasSuffix(name, "@.service") {
				continue
			}
			checked++
			if !listed[name] {
				t.Errorf("%s: %s is installed but not listed", scope, name)
			}
			if states[name] != state {
				t.Errorf("%s: %s: panel says %q, systemctl %q", scope, name, states[name], state)
			}
		}
		t.Logf("%s: %d services listed, %d installed files compared", scope, len(units), checked)
	}
}
