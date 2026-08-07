package financerecurring

import (
	"fmt"
	"strings"
	"time"
)

const (
	dateLayout      = "2006-01-02"
	shortTimeLayout = "15:04"
	timeLayout      = "15:04:05"
)

// FirstOccurrence calculates the first scheduled UTC instant from a local schedule.
func FirstOccurrence(schedule RecurringSchedule) (time.Time, error) {
	loc, start, end, err := validateSchedule(schedule)
	if err != nil {
		return time.Time{}, err
	}
	date := start
	switch schedule.Frequency {
	case "daily":
	case "weekly":
		delta := (int(*schedule.Weekday) - int(date.Weekday()) + 7) % 7
		date = date.AddDate(0, 0, delta)
	case "monthly":
		date = monthdayDate(date.Year(), date.Month(), *schedule.Monthday, loc)
		if date.Before(start) {
			date = monthdayDate(date.Year(), date.Month()+1, *schedule.Monthday, loc)
		}
	default:
		return time.Time{}, fmt.Errorf("unsupported recurring frequency %q", schedule.Frequency)
	}
	if end != nil && dateOnly(date).After(dateOnly(*end)) {
		return time.Time{}, nil
	}
	return resolveWallClock(date, schedule.LocalTime, loc)
}

// NextOccurrence advances a scheduled UTC instant using the rule's local date.
func NextOccurrence(schedule RecurringSchedule, previous time.Time) (time.Time, error) {
	loc, _, end, err := validateSchedule(schedule)
	if err != nil {
		return time.Time{}, err
	}
	localDate := dateOnly(previous.In(loc))
	var nextDate time.Time
	switch schedule.Frequency {
	case "daily":
		nextDate = localDate.AddDate(0, 0, schedule.Interval)
	case "weekly":
		nextDate = localDate.AddDate(0, 0, 7*schedule.Interval)
	case "monthly":
		nextDate = monthdayDate(localDate.Year(), time.Month(int(localDate.Month())+schedule.Interval), *schedule.Monthday, loc)
	default:
		return time.Time{}, fmt.Errorf("unsupported recurring frequency %q", schedule.Frequency)
	}
	if end != nil && dateOnly(nextDate).After(dateOnly(*end)) {
		return time.Time{}, nil
	}
	return resolveWallClock(nextDate, schedule.LocalTime, loc)
}

func validateSchedule(schedule RecurringSchedule) (*time.Location, time.Time, *time.Time, error) {
	if schedule.Interval < 1 {
		return nil, time.Time{}, nil, fmt.Errorf("interval must be positive")
	}
	if schedule.Timezone == "" {
		return nil, time.Time{}, nil, fmt.Errorf("timezone is required")
	}
	loc, err := time.LoadLocation(schedule.Timezone)
	if err != nil {
		return nil, time.Time{}, nil, fmt.Errorf("invalid timezone: %w", err)
	}
	start, err := parseDate(schedule.StartDate, loc)
	if err != nil {
		return nil, time.Time{}, nil, fmt.Errorf("invalid start date: %w", err)
	}
	var end *time.Time
	if schedule.EndDate != nil && strings.TrimSpace(*schedule.EndDate) != "" {
		value, parseErr := parseDate(*schedule.EndDate, loc)
		if parseErr != nil {
			return nil, time.Time{}, nil, fmt.Errorf("invalid end date: %w", parseErr)
		}
		if value.Before(start) {
			return nil, time.Time{}, nil, fmt.Errorf("end date must not be before start date")
		}
		end = &value
	}
	if _, _, _, err := parseLocalTime(schedule.LocalTime); err != nil {
		return nil, time.Time{}, nil, err
	}
	switch schedule.Frequency {
	case "daily":
		if schedule.Weekday != nil || schedule.Monthday != nil {
			return nil, time.Time{}, nil, fmt.Errorf("daily schedule cannot set weekday or monthday")
		}
	case "weekly":
		if schedule.Weekday == nil || *schedule.Weekday < 0 || *schedule.Weekday > 6 || schedule.Monthday != nil {
			return nil, time.Time{}, nil, fmt.Errorf("weekly schedule requires weekday 0 through 6")
		}
	case "monthly":
		if schedule.Monthday == nil || *schedule.Monthday < 1 || *schedule.Monthday > 31 || schedule.Weekday != nil {
			return nil, time.Time{}, nil, fmt.Errorf("monthly schedule requires monthday 1 through 31")
		}
	default:
		return nil, time.Time{}, nil, fmt.Errorf("frequency must be daily, weekly, or monthly")
	}
	return loc, start, end, nil
}

func parseDate(value string, loc *time.Location) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, fmt.Errorf("date is required")
	}
	parsed, err := time.ParseInLocation(dateLayout, value, loc)
	if err != nil {
		return time.Time{}, err
	}
	return dateOnly(parsed), nil
}

func parseLocalTime(value string) (hour, minute, second int, err error) {
	value = strings.TrimSpace(value)
	if len(value) == len(shortTimeLayout) {
		parsed, parseErr := time.Parse(shortTimeLayout, value)
		if parseErr != nil {
			return 0, 0, 0, fmt.Errorf("local time must use HH:MM or HH:MM:SS")
		}
		return parsed.Hour(), parsed.Minute(), 0, nil
	}
	parsed, parseErr := time.Parse(timeLayout, value)
	if parseErr != nil {
		return 0, 0, 0, fmt.Errorf("local time must use HH:MM or HH:MM:SS")
	}
	return parsed.Hour(), parsed.Minute(), parsed.Second(), nil
}

func monthdayDate(year int, month time.Month, requested int, loc *time.Location) time.Time {
	first := time.Date(year, month, 1, 0, 0, 0, 0, loc)
	lastDay := time.Date(year, month+1, 0, 0, 0, 0, 0, loc).Day()
	day := requested
	if day > lastDay {
		day = lastDay
	}
	return time.Date(first.Year(), first.Month(), day, 0, 0, 0, 0, loc)
}

func dateOnly(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, value.Location())
}

func sameWall(left, right time.Time) bool {
	return left.Year() == right.Year() && left.Month() == right.Month() && left.Day() == right.Day() && left.Hour() == right.Hour() && left.Minute() == right.Minute() && left.Second() == right.Second()
}

// resolveWallClock searches forward through a DST gap and chooses the earliest
// instant when a wall clock value occurs twice.
func resolveWallClock(date time.Time, localTime string, loc *time.Location) (time.Time, error) {
	hour, minute, second, err := parseLocalTime(localTime)
	if err != nil {
		return time.Time{}, err
	}
	wall := time.Date(date.Year(), date.Month(), date.Day(), hour, minute, second, 0, time.UTC)
	for offset := time.Duration(0); offset <= 48*time.Hour; offset += time.Second {
		wanted := wall.Add(offset)
		candidate := time.Date(wanted.Year(), wanted.Month(), wanted.Day(), wanted.Hour(), wanted.Minute(), wanted.Second(), 0, loc)
		if !sameWall(candidate, wanted) {
			continue
		}
		first := candidate
		for delta := -4 * time.Hour; delta <= 4*time.Hour; delta += time.Minute {
			probe := candidate.Add(delta)
			if sameWall(probe, wanted) && probe.Before(first) {
				first = probe
			}
		}
		return first.UTC(), nil
	}
	return time.Time{}, fmt.Errorf("local time cannot be resolved in timezone %s", loc.String())
}
