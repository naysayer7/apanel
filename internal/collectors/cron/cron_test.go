package cron

import (
	"testing"
	"time"
)

func TestParseCrontab(t *testing.T) {
	now := time.Date(2026, time.November, 4, 10, 30, 0, 0, time.UTC)
	data := []byte(`SHELL=/bin/bash
MAILTO=root
# comment
01 * * * * root run-parts /etc/cron.hourly
@reboot  www   /usr/bin/start.sh  --flag "a  b"
CRON_TZ=Asia/Tokyo
0 3 * * * root backup.sh
61 * * * * root broken.sh
*/5 *
`)
	jobs := parseCrontab("/etc/crontab", data, true, "", now)
	if len(jobs) != 5 {
		t.Fatalf("got %d jobs, want 5: %+v", len(jobs), jobs)
	}

	hourly := jobs[0]
	if hourly.User != "root" || hourly.Schedule != "01 * * * *" || hourly.Command != "run-parts /etc/cron.hourly" || hourly.Line != 4 {
		t.Errorf("hourly: %+v", hourly)
	}
	if got := time.Unix(hourly.NextRun, 0).UTC(); !got.Equal(time.Date(2026, 11, 4, 11, 1, 0, 0, time.UTC)) {
		t.Errorf("hourly next run: %v", got)
	}

	reboot := jobs[1]
	if reboot.User != "www" || reboot.Schedule != "@reboot" || reboot.Command != `/usr/bin/start.sh  --flag "a  b"` || reboot.NextRun != 0 {
		t.Errorf("reboot: %+v", reboot)
	}

	// 03:00 in Tokyo is 18:00 UTC of the previous day
	if got := time.Unix(jobs[2].NextRun, 0).UTC(); !got.Equal(time.Date(2026, 11, 4, 18, 0, 0, 0, time.UTC)) {
		t.Errorf("CRON_TZ next run: %v", got)
	}

	if jobs[3].Error == "" || jobs[3].NextRun != 0 {
		t.Errorf("invalid minute: %+v", jobs[3])
	}
	if jobs[4].Error == "" {
		t.Errorf("truncated line: %+v", jobs[4])
	}
}

func TestParseUserCrontab(t *testing.T) {
	jobs := parseCrontab("crontab -l", []byte("@daily echo hi\n"), false, "alice", time.Now())
	if len(jobs) != 1 || jobs[0].User != "alice" || jobs[0].Command != "echo hi" {
		t.Errorf("%+v", jobs)
	}
}

func TestParseAnacrontab(t *testing.T) {
	jobs := parseAnacrontab([]byte("RANDOM_DELAY=45\n1\t5\tcron.daily\t\tnice run-parts /etc/cron.daily\n@monthly 45\tcron.monthly\t\tnice run-parts /etc/cron.monthly\n"))
	if len(jobs) != 2 || jobs[0].Period != "1" || jobs[0].Delay != "5" || jobs[0].ID != "cron.daily" || jobs[0].Command != "nice run-parts /etc/cron.daily" || jobs[1].Period != "@monthly" {
		t.Errorf("%+v", jobs)
	}
}
