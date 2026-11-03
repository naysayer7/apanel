package cron

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Schedule is a parsed five-field cron expression, see crontab(5).
type Schedule struct {
	minute, hour, dom, month, dow uint64 // Bit sets of allowed values
	// When both day fields are restricted, a day matching either of them is enough
	domRestricted, dowRestricted bool
}

var macros = map[string]string{
	"@yearly":   "0 0 1 1 *",
	"@annually": "0 0 1 1 *",
	"@monthly":  "0 0 1 * *",
	"@weekly":   "0 0 * * 0",
	"@daily":    "0 0 * * *",
	"@midnight": "0 0 * * *",
	"@hourly":   "0 * * * *",
}

var monthNames = []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
var dayNames = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

// ParseSchedule parses "m h dom mon dow" or a macro like "@daily". "@reboot" has no schedule.
func ParseSchedule(spec string) (*Schedule, error) {
	if expanded, ok := macros[strings.ToLower(spec)]; ok {
		spec = expanded
	}
	fields := strings.Fields(spec)
	if len(fields) != 5 {
		return nil, fmt.Errorf("expected 5 fields, got %d", len(fields))
	}

	s := &Schedule{}
	var err error
	if s.minute, err = parseField(fields[0], 0, 59, nil, 0); err != nil {
		return nil, fmt.Errorf("minute: %w", err)
	}
	if s.hour, err = parseField(fields[1], 0, 23, nil, 0); err != nil {
		return nil, fmt.Errorf("hour: %w", err)
	}
	if s.dom, err = parseField(fields[2], 1, 31, nil, 0); err != nil {
		return nil, fmt.Errorf("day of month: %w", err)
	}
	if s.month, err = parseField(fields[3], 1, 12, monthNames, 1); err != nil {
		return nil, fmt.Errorf("month: %w", err)
	}
	if s.dow, err = parseField(fields[4], 0, 7, dayNames, 0); err != nil {
		return nil, fmt.Errorf("day of week: %w", err)
	}
	// Sunday is both 0 and 7
	if s.dow&(1<<7) != 0 {
		s.dow |= 1
	}
	s.domRestricted = !strings.HasPrefix(fields[2], "*")
	s.dowRestricted = !strings.HasPrefix(fields[4], "*")
	return s, nil
}

// parseField parses a comma separated list of "*", "a", "a-b", each optionally followed by "/step".
// names are accepted instead of numbers, the first name having the value nameBase.
func parseField(field string, min, max int, names []string, nameBase int) (uint64, error) {
	var bits uint64
	for _, part := range strings.Split(field, ",") {
		rangePart, stepPart, hasStep := strings.Cut(part, "/")
		step := 1
		if hasStep {
			var err error
			if step, err = strconv.Atoi(stepPart); err != nil || step <= 0 {
				return 0, fmt.Errorf("invalid step %q", stepPart)
			}
		}

		var from, to int
		if rangePart == "*" {
			from, to = min, max
		} else {
			fromPart, toPart, isRange := strings.Cut(rangePart, "-")
			var err error
			if from, err = parseValue(fromPart, names, nameBase); err != nil {
				return 0, err
			}
			to = from
			if isRange {
				if to, err = parseValue(toPart, names, nameBase); err != nil {
					return 0, err
				}
			} else if hasStep {
				// "a/n" means from a to the maximum
				to = max
			}
		}
		if from < min || to > max || from > to {
			return 0, fmt.Errorf("%q is out of range %d-%d", rangePart, min, max)
		}
		for v := from; v <= to; v += step {
			bits |= 1 << v
		}
	}
	return bits, nil
}

func parseValue(s string, names []string, nameBase int) (int, error) {
	for i, name := range names {
		if strings.EqualFold(s, name) {
			return i + nameBase, nil
		}
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid value %q", s)
	}
	return v, nil
}

func (s *Schedule) matchesDay(t time.Time) bool {
	dom := s.dom&(1<<t.Day()) != 0
	dow := s.dow&(1<<int(t.Weekday())) != 0
	if s.domRestricted && s.dowRestricted {
		return dom || dow
	}
	return dom && dow
}

// Next returns the first time after t matching the schedule, in t's location.
// It returns the zero time if there is none within 5 years (e.g. "0 0 30 2 *").
func (s *Schedule) Next(t time.Time) time.Time {
	t = t.Truncate(time.Minute).Add(time.Minute)
	limit := t.AddDate(5, 0, 0)
	for t.Before(limit) {
		switch {
		case s.month&(1<<int(t.Month())) == 0:
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
		case !s.matchesDay(t):
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
		case s.hour&(1<<t.Hour()) == 0:
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, t.Location())
		case s.minute&(1<<t.Minute()) == 0:
			t = t.Add(time.Minute)
		default:
			return t
		}
	}
	return time.Time{}
}
