package cron

import (
	"testing"
	"time"
)

func TestScheduleNext(t *testing.T) {
	// A Wednesday
	from := time.Date(2026, time.November, 4, 10, 30, 15, 0, time.UTC)
	tests := []struct {
		spec string
		want string
	}{
		{"* * * * *", "2026-11-04 10:31"},
		{"01 * * * *", "2026-11-04 11:01"},
		{"*/15 * * * *", "2026-11-04 10:45"},
		{"30 10 * * *", "2026-11-05 10:30"},
		{"0 3 * * *", "2026-11-05 03:00"},
		{"@daily", "2026-11-05 00:00"},
		{"@hourly", "2026-11-04 11:00"},
		{"@weekly", "2026-11-08 00:00"},
		{"@monthly", "2026-12-01 00:00"},
		{"@yearly", "2027-01-01 00:00"},
		{"0 9 * * mon-fri", "2026-11-05 09:00"},
		{"0 9 * * sat,sun", "2026-11-07 09:00"},
		{"0 0 * * 7", "2026-11-08 00:00"},
		{"0 0 1 jan *", "2027-01-01 00:00"},
		{"5/20 * * * *", "2026-11-04 10:45"},
		{"0 8-18/4 * * *", "2026-11-04 12:00"},
		{"0 0 29 2 *", "2028-02-29 00:00"},
		// Both day fields restricted: either matches (the 13th, or any Friday)
		{"0 0 13 * fri", "2026-11-06 00:00"},
		// Only the day of month restricted: any 13th, whatever the weekday
		{"0 0 13 * *", "2026-11-13 00:00"},
		{"0 0 4 * *", "2026-12-04 00:00"},
		// Only the day of week restricted: any Monday
		{"0 0 * * mon", "2026-11-09 00:00"},
	}
	for _, tt := range tests {
		s, err := ParseSchedule(tt.spec)
		if err != nil {
			t.Errorf("%q: %v", tt.spec, err)
			continue
		}
		if got := s.Next(from).Format("2006-01-02 15:04"); got != tt.want {
			t.Errorf("%q: got %s, want %s", tt.spec, got, tt.want)
		}
	}
}

func TestScheduleNever(t *testing.T) {
	s, err := ParseSchedule("0 0 30 2 *")
	if err != nil {
		t.Fatal(err)
	}
	if next := s.Next(time.Now()); !next.IsZero() {
		t.Errorf("got %v, want no next run", next)
	}
}

func TestParseScheduleErrors(t *testing.T) {
	for _, spec := range []string{"", "* * * *", "60 * * * *", "* 24 * * *", "* * 0 * *", "*/0 * * * *", "5-1 * * * *", "* * * foo *", "@reboot"} {
		if _, err := ParseSchedule(spec); err == nil {
			t.Errorf("%q: expected an error", spec)
		}
	}
}
