package systemd

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const (
	MaxLogLines = 10000
	// Debug, everything
	MaxPriority = 7
)

type LogEntry struct {
	// Unix time in microseconds
	Time int64 `json:"time"`
	// syslog priority: 0 emergency, 1 alert, 2 critical, 3 error, 4 warning, 5 notice, 6 info, 7 debug
	Priority   int    `json:"priority"`
	Message    string `json:"message"`
	PID        int    `json:"pid,omitempty"`
	Identifier string `json:"identifier,omitempty"`
	// Position in the journal, to follow from it
	Cursor string `json:"cursor"`
}

type Logs struct {
	Entries []LogEntry `json:"entries"`
	// Why entries may be missing, e.g. no permission to read the system journal
	Warning string `json:"warning,omitempty"`
}

// journalArgs selects the logs of a service up to a priority.
func journalArgs(scope Scope, name string, maxPriority int) ([]string, error) {
	if err := ValidateUnit(name); err != nil {
		return nil, err
	}
	if maxPriority < 0 || maxPriority > MaxPriority {
		return nil, fmt.Errorf("priority %d is out of range 0-%d", maxPriority, MaxPriority)
	}
	unit := "--unit=" + name
	if scope == ScopeUser {
		unit = "--user-unit=" + name
	}
	return []string{"--no-pager", unit, "--priority=" + strconv.Itoa(maxPriority)}, nil
}

// ExportLogs streams the retained journal without the preview line limit or following new entries.
func ExportLogs(ctx context.Context, scope Scope, name string, maxPriority int, dst io.Writer) error {
	args, err := journalArgs(scope, name, maxPriority)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "journalctl", append(args, "--output=short-iso", "--full")...)
	cmd.Env = append(os.Environ(), "SYSTEMD_COLORS=0", "LC_ALL=C.UTF-8")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdout = dst
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("journalctl: %s", strings.TrimSpace(stderr.String()+" "+err.Error()))
	}
	return nil
}

// ReadLogs returns the last lines of the logs of a service, oldest first.
func ReadLogs(ctx context.Context, scope Scope, name string, lines, maxPriority int) (Logs, error) {
	args, err := journalArgs(scope, name, maxPriority)
	if err != nil {
		return Logs{}, err
	}
	lines = min(max(lines, 1), MaxLogLines)
	args = append(args, "--output=json", "--lines="+strconv.Itoa(lines))

	cmd := exec.CommandContext(ctx, "journalctl", args...)
	cmd.Env = append(os.Environ(), "SYSTEMD_PAGER=", "LC_ALL=C.UTF-8")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return Logs{}, fmt.Errorf("journalctl: %s", strings.TrimSpace(stderr.String()+" "+err.Error()))
	}

	logs := Logs{Entries: []LogEntry{}}
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		if entry, err := parseEntry(scanner.Bytes()); err == nil {
			logs.Entries = append(logs.Entries, entry)
		}
	}
	// Without access to the system journal, journalctl succeeds with nothing and says why
	if msg := strings.TrimSpace(stderr.String()); msg != "" {
		logs.Warning = msg
	}
	return logs, scanner.Err()
}

// FollowLogs calls send for every new log entry of a service, after the entry at cursor
// (or from now on without one), until ctx is cancelled or send fails.
func FollowLogs(ctx context.Context, scope Scope, name string, maxPriority int, cursor string, send func(LogEntry) error) error {
	args, err := journalArgs(scope, name, maxPriority)
	if err != nil {
		return err
	}
	args = append(args, "--output=json", "--follow")
	if cursor != "" {
		args = append(args, "--after-cursor="+cursor)
	} else {
		args = append(args, "--lines=0")
	}

	cmd := exec.CommandContext(ctx, "journalctl", args...)
	cmd.Env = append(os.Environ(), "SYSTEMD_PAGER=", "LC_ALL=C.UTF-8")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	// Stops journalctl however this returns
	defer func() {
		cmd.Cancel()
		cmd.Wait()
	}()

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		entry, err := parseEntry(scanner.Bytes())
		if err != nil {
			continue
		}
		if err := send(entry); err != nil {
			return err
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return scanner.Err()
}

// parseEntry parses a line of journalctl --output=json.
func parseEntry(line []byte) (LogEntry, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(line, &fields); err != nil {
		return LogEntry{}, err
	}
	str := func(key string) string {
		var s string
		json.Unmarshal(fields[key], &s)
		return s
	}

	entry := LogEntry{
		Message:    message(fields["MESSAGE"]),
		Identifier: str("SYSLOG_IDENTIFIER"),
		Cursor:     str("__CURSOR"),
		// Entries without a priority are informational, as journalctl shows them
		Priority: 6,
	}
	if entry.Cursor == "" {
		return LogEntry{}, errors.New("entry without a cursor")
	}
	if entry.Identifier == "" {
		entry.Identifier = str("_COMM")
	}
	entry.Time, _ = strconv.ParseInt(str("__REALTIME_TIMESTAMP"), 10, 64)
	entry.PID, _ = strconv.Atoi(str("_PID"))
	if p, err := strconv.Atoi(str("PRIORITY")); err == nil && p >= 0 && p <= MaxPriority {
		entry.Priority = p
	}
	return entry, nil
}

// message decodes MESSAGE, which journalctl writes as a string, as an array of bytes when it
// isn't valid UTF-8, or as null when it's larger than journalctl shows (64 KiB by default).
func message(raw json.RawMessage) string {
	switch string(raw) {
	case "":
		return ""
	case "null":
		return "[message too large to show]"
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var b []byte
	var numbers []int
	if json.Unmarshal(raw, &numbers) == nil {
		b = make([]byte, len(numbers))
		for i, n := range numbers {
			b[i] = byte(n)
		}
		return strings.ToValidUTF8(string(b), "�")
	}
	return "[message too large to show]"
}
