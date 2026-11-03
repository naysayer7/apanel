// Package cron lists cron jobs from user crontabs, system crontabs, periodic script
// directories and anacrontab.
package cron

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Job struct {
	// File the job is defined in, or "crontab -l"
	Source string `json:"source"`
	Line   int    `json:"line"`
	User   string `json:"user"`
	// As written: "01 * * * *", "@daily", "@reboot"...
	Schedule string `json:"schedule"`
	Command  string `json:"command"`
	// Unix timestamp in seconds, absent for @reboot jobs and invalid schedules
	NextRun int64 `json:"nextRun,omitempty"`
	// Why the schedule couldn't be parsed
	Error string `json:"error,omitempty"`
}

// Script is a file in /etc/cron.{hourly,daily,weekly,monthly}, run by run-parts.
type Script struct {
	Period string `json:"period"`
	Path   string `json:"path"`
	// run-parts skips files that aren't executable
	Executable bool `json:"executable"`
}

// AnacronJob is a line of /etc/anacrontab, see anacrontab(5).
type AnacronJob struct {
	// Days ("1", "7") or "@monthly"
	Period string `json:"period"`
	// Minutes to wait after anacron starts
	Delay   string `json:"delay"`
	ID      string `json:"id"`
	Command string `json:"command"`
}

type Tables struct {
	Jobs     []Job        `json:"jobs"`
	Scripts  []Script     `json:"scripts"`
	Anacron  []AnacronJob `json:"anacron"`
	Warnings []string     `json:"warnings"`
}

const (
	systemCrontab = "/etc/crontab"
	systemCronDir = "/etc/cron.d"
	anacrontab    = "/etc/anacrontab"
)

// Debian keeps user crontabs in a subdirectory, Fedora/RHEL directly in /var/spool/cron
var spoolDirs = []string{"/var/spool/cron/crontabs", "/var/spool/cron"}

var periods = []string{"hourly", "daily", "weekly", "monthly"}

var envLine = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*\s*=`)

// List reads every cron table it has access to.
func List() Tables {
	t := Tables{Jobs: []Job{}, Scripts: []Script{}, Anacron: []AnacronJob{}, Warnings: []string{}}
	now := time.Now()

	t.Jobs = append(t.Jobs, userJobs(&t, now)...)

	systemFiles := []string{systemCrontab}
	if entries, err := os.ReadDir(systemCronDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && !skippedName(e.Name()) {
				systemFiles = append(systemFiles, filepath.Join(systemCronDir, e.Name()))
			}
		}
	}
	for _, path := range systemFiles {
		data, err := os.ReadFile(path)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				t.Warnings = append(t.Warnings, err.Error())
			}
			continue
		}
		t.Jobs = append(t.Jobs, parseCrontab(path, data, true, "", now)...)
	}

	for _, period := range periods {
		dir := "/etc/cron." + period
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || skippedName(e.Name()) {
				continue
			}
			info, err := e.Info()
			executable := err == nil && info.Mode()&0o111 != 0
			t.Scripts = append(t.Scripts, Script{Period: period, Path: filepath.Join(dir, e.Name()), Executable: executable})
		}
	}

	if data, err := os.ReadFile(anacrontab); err == nil {
		t.Anacron = parseAnacrontab(data)
	}
	return t
}

// userJobs reads all user crontabs from the spool directory, which only root can do.
// Otherwise it falls back to the crontab of the user the panel runs as.
func userJobs(t *Tables, now time.Time) []Job {
	for _, dir := range spoolDirs {
		entries, err := os.ReadDir(dir)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			break
		}
		var jobs []Job
		for _, e := range entries {
			if e.IsDir() || skippedName(e.Name()) {
				continue
			}
			path := filepath.Join(dir, e.Name())
			data, err := os.ReadFile(path)
			if err != nil {
				t.Warnings = append(t.Warnings, err.Error())
				continue
			}
			// The file is named after its user
			jobs = append(jobs, parseCrontab(path, data, false, e.Name(), now)...)
		}
		return jobs
	}

	current, err := user.Current()
	if err != nil {
		t.Warnings = append(t.Warnings, err.Error())
		return nil
	}
	if current.Uid != "0" {
		t.Warnings = append(t.Warnings, "Only the crontab of "+current.Username+" is shown: crontabs of other users are only readable when the panel runs as root")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "crontab", "-l")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		// "no crontab for <user>" is not an error
		if !strings.Contains(stderr.String(), "no crontab") {
			t.Warnings = append(t.Warnings, "crontab -l: "+strings.TrimSpace(stderr.String()+" "+err.Error()))
		}
		return nil
	}
	return parseCrontab("crontab -l", stdout.Bytes(), false, current.Username, now)
}

// parseCrontab parses a crontab, see crontab(5). System crontabs have a user field after the schedule.
func parseCrontab(source string, data []byte, system bool, defaultUser string, now time.Time) []Job {
	var jobs []Job
	location := now.Location()
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if envLine.MatchString(line) {
			name, value, _ := strings.Cut(line, "=")
			if strings.TrimSpace(name) == "CRON_TZ" {
				if loc, err := time.LoadLocation(strings.Trim(strings.TrimSpace(value), `"'`)); err == nil {
					location = loc
				}
			}
			continue
		}

		// cronie allows "-" before the schedule to disable logging of the job
		line = strings.TrimPrefix(line, "-")
		scheduleFields := 5
		if strings.HasPrefix(line, "@") {
			scheduleFields = 1
		}
		userFields := 0
		if system {
			userFields = 1
		}
		fields, command := cutFields(line, scheduleFields+userFields)
		if len(fields) < scheduleFields+userFields || command == "" {
			jobs = append(jobs, Job{Source: source, Line: i + 1, User: defaultUser, Schedule: line, Error: "Invalid line"})
			continue
		}

		job := Job{
			Source:   source,
			Line:     i + 1,
			User:     defaultUser,
			Schedule: strings.Join(fields[:scheduleFields], " "),
			Command:  command,
		}
		if system {
			job.User = fields[scheduleFields]
		}
		if job.Schedule != "@reboot" {
			schedule, err := ParseSchedule(job.Schedule)
			if err != nil {
				job.Error = err.Error()
			} else if next := schedule.Next(now.In(location)); !next.IsZero() {
				job.NextRun = next.Unix()
			}
		}
		jobs = append(jobs, job)
	}
	return jobs
}

func parseAnacrontab(data []byte) []AnacronJob {
	var jobs []AnacronJob
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || envLine.MatchString(line) {
			continue
		}
		fields, command := cutFields(line, 3)
		if len(fields) < 3 {
			continue
		}
		jobs = append(jobs, AnacronJob{Period: fields[0], Delay: fields[1], ID: fields[2], Command: command})
	}
	return jobs
}

// cutFields splits off the first n whitespace separated fields and returns the rest of the line as is.
func cutFields(line string, n int) ([]string, string) {
	fields := make([]string, 0, n)
	rest := line
	for len(fields) < n {
		rest = strings.TrimLeft(rest, " \t")
		if rest == "" {
			break
		}
		end := strings.IndexAny(rest, " \t")
		if end == -1 {
			end = len(rest)
		}
		fields = append(fields, rest[:end])
		rest = rest[end:]
	}
	return fields, strings.TrimSpace(rest)
}

// skippedName reports files cron and run-parts ignore: backups and package manager leftovers.
func skippedName(name string) bool {
	if strings.HasPrefix(name, ".") || strings.HasSuffix(name, "~") {
		return true
	}
	return slices.ContainsFunc([]string{".rpmsave", ".rpmorig", ".rpmnew", ".dpkg-old", ".dpkg-dist", ".dpkg-new", ".swp", ",v"}, func(suffix string) bool {
		return strings.HasSuffix(name, suffix)
	})
}
