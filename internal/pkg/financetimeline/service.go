package financetimeline

import (
	"context"
	"sort"
	"time"

	"github.com/icowan/cardbill/internal/encode"
	timelineRepository "github.com/icowan/cardbill/internal/repository/financetimeline"
)

type Service interface {
	Calendar(context.Context, uint, string, string) (*CalendarResponse, error)
	Timeline(context.Context, uint, string, string, string, []string) (*TimelineResponse, error)
}

type service struct {
	repository timelineRepository.Repository
}

func NewService(repository timelineRepository.Repository) Service {
	return &service{repository: repository}
}

func (s *service) Calendar(ctx context.Context, accountID uint, bookPublicID, month string) (*CalendarResponse, error) {
	result, err := s.repository.ListCalendar(ctx, accountID, bookPublicID, month)
	if err != nil {
		return nil, err
	}
	location, err := time.LoadLocation(result.Timezone)
	if err != nil {
		return nil, invalidTimezoneError()
	}
	return &CalendarResponse{Month: month, Timezone: result.Timezone, Items: projectEvents(result.Events, location)}, nil
}

func (s *service) Timeline(ctx context.Context, accountID uint, bookPublicID, from, to string, types []string) (*TimelineResponse, error) {
	result, err := s.repository.ListTimeline(ctx, accountID, bookPublicID, from, to, types)
	if err != nil {
		return nil, err
	}
	location, err := time.LoadLocation(result.Timezone)
	if err != nil {
		return nil, invalidTimezoneError()
	}
	return &TimelineResponse{From: from, To: to, Timezone: result.Timezone, Items: projectEvents(result.Events, location)}, nil
}

func invalidTimezoneError() error {
	return encode.NewFinanceError(encode.FinanceValidation, "账本时区无效")
}

func projectEvents(events []timelineRepository.Event, location *time.Location) []EventResponse {
	items := make([]EventResponse, 0, len(events))
	for _, event := range events {
		items = append(items, EventResponse{ID: event.ID, SourceID: event.SourceID, Type: event.Type, Kind: event.Kind, Title: event.Title, Status: event.Status, Period: event.Period, AmountFen: event.AmountFen, EventAt: event.At.UTC().Format(time.RFC3339Nano), LocalDate: event.At.In(location).Format("2006-01-02"), Actual: event.Actual, Scheduled: event.Scheduled})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].LocalDate != items[j].LocalDate {
			return items[i].LocalDate < items[j].LocalDate
		}
		left, _ := time.Parse(time.RFC3339Nano, items[i].EventAt)
		right, _ := time.Parse(time.RFC3339Nano, items[j].EventAt)
		if !left.Equal(right) {
			return left.Before(right)
		}
		if items[i].Type != items[j].Type {
			return items[i].Type < items[j].Type
		}
		return items[i].SourceID < items[j].SourceID
	})
	return items
}
