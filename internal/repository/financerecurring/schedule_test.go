package financerecurring

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestScheduleMonthlyClampsToMonthEnd(t *testing.T) {
	schedule := RecurringSchedule{
		Frequency: "monthly", Interval: 1, LocalTime: "09:00", Monthday: intPointer(31),
		Timezone: "Asia/Shanghai", StartDate: "2024-01-31",
	}
	first, err := FirstOccurrence(schedule)
	require.NoError(t, err)
	require.Equal(t, "2024-01-31T01:00:00Z", first.Format(time.RFC3339))

	february, err := NextOccurrence(schedule, first)
	require.NoError(t, err)
	require.Equal(t, "2024-02-29T01:00:00Z", february.Format(time.RFC3339))

	march, err := NextOccurrence(schedule, february)
	require.NoError(t, err)
	require.Equal(t, "2024-03-31T01:00:00Z", march.Format(time.RFC3339))
}

func TestScheduleWeeklyHonorsIntervalAndWeekday(t *testing.T) {
	schedule := RecurringSchedule{
		Frequency: "weekly", Interval: 2, LocalTime: "09:00", Weekday: intPointer(1),
		Timezone: "Asia/Shanghai", StartDate: "2024-01-02",
	}
	first, err := FirstOccurrence(schedule)
	require.NoError(t, err)
	require.Equal(t, "2024-01-08T01:00:00Z", first.Format(time.RFC3339))
	next, err := NextOccurrence(schedule, first)
	require.NoError(t, err)
	require.Equal(t, "2024-01-22T01:00:00Z", next.Format(time.RFC3339))
}

func TestScheduleDSTGapMovesForward(t *testing.T) {
	schedule := RecurringSchedule{
		Frequency: "daily", Interval: 1, LocalTime: "02:30", Timezone: "America/New_York", StartDate: "2024-03-10",
	}
	occurrence, err := FirstOccurrence(schedule)
	require.NoError(t, err)
	require.Equal(t, "2024-03-10T07:00:00Z", occurrence.Format(time.RFC3339))
}

func TestScheduleDSTFoldUsesFirstInstant(t *testing.T) {
	schedule := RecurringSchedule{
		Frequency: "daily", Interval: 1, LocalTime: "01:30", Timezone: "America/New_York", StartDate: "2024-11-03",
	}
	occurrence, err := FirstOccurrence(schedule)
	require.NoError(t, err)
	require.Equal(t, "2024-11-03T05:30:00Z", occurrence.Format(time.RFC3339))
}

func TestScheduleRejectsInvalidBoundary(t *testing.T) {
	_, err := FirstOccurrence(RecurringSchedule{
		Frequency: "weekly", Interval: 1, LocalTime: "09:00", Weekday: intPointer(7), Timezone: "Asia/Shanghai", StartDate: "2024-01-01",
	})
	require.Error(t, err)

	end := "2023-12-31"
	_, err = FirstOccurrence(RecurringSchedule{
		Frequency: "daily", Interval: 1, LocalTime: "09:00", Timezone: "Asia/Shanghai", StartDate: "2024-01-01", EndDate: &end,
	})
	require.Error(t, err)
}

func intPointer(value int) *int { return &value }
