package financerecurring

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kit/log"
	recurringrepo "github.com/icowan/cardbill/internal/repository/financerecurring"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestMatchCategoryOnlyAppliesWhenCallerHasNoCategory(t *testing.T) {
	spy := &recurringRepositorySpy{}
	service := NewService(spy)

	matched, err := service.MatchCategory(context.Background(), 7, "book", "merchant", "already-selected")
	require.NoError(t, err)
	require.Nil(t, matched)
	require.Equal(t, 0, spy.matchCalls)

	matched, err = service.MatchCategory(context.Background(), 7, "book", "merchant", "")
	require.NoError(t, err)
	require.Equal(t, "rule", matched.RuleID)
	require.Equal(t, 1, spy.matchCalls)
}

func TestMerchantRulePriorityDistinguishesOmittedFromExplicitZero(t *testing.T) {
	current := &recurringrepo.MerchantRule{ID: "rule-1", Merchant: "coffee", CategoryID: "category-1", Priority: 7, Enabled: true}
	spy := &merchantRuleRepositorySpy{current: current}
	service := NewService(spy)
	zero := 0

	_, err := service.UpdateMerchantRule(context.Background(), 7, "book", current.ID, MerchantRuleRequest{Priority: &zero})
	require.NoError(t, err)
	require.Equal(t, 0, spy.updated.Priority)

	_, err = service.UpdateMerchantRule(context.Background(), 7, "book", current.ID, MerchantRuleRequest{})
	require.NoError(t, err)
	require.Equal(t, current.Priority, spy.updated.Priority)
}

func TestCreateMerchantRuleDefaultsPriorityToZero(t *testing.T) {
	spy := &merchantRuleRepositorySpy{}
	service := NewService(spy)

	_, err := service.CreateMerchantRule(context.Background(), 7, "book", MerchantRuleRequest{})
	require.NoError(t, err)
	require.Equal(t, 0, spy.created.Priority)
}

func TestServiceLoggingAndTracingCaptureErrors(t *testing.T) {
	spy := &recurringServiceSpy{err: errors.New("service failure")}
	var output logBuffer
	logged := NewLogging(log.NewLogfmtLogger(&output))(spy)
	_, err := logged.ListMerchantRules(context.Background(), 42, "book-1")
	require.ErrorIs(t, err, spy.err)
	require.Contains(t, output.String(), "service=financerecurring")
	require.Contains(t, output.String(), "method=ListMerchantRules")
	require.Contains(t, output.String(), "accountId=42")
	require.Contains(t, output.String(), "bookId=book-1")
	require.Contains(t, output.String(), `err="service failure"`)

	exporter := tracetest.NewInMemoryExporter()
	provider := trace.NewTracerProvider(trace.WithSyncer(exporter))
	traced := NewTracing(provider.Tracer("financerecurring-test"))(spy)
	_, err = traced.ListMerchantRules(context.Background(), 42, "book-1")
	require.ErrorIs(t, err, spy.err)
	require.NoError(t, provider.ForceFlush(context.Background()))
	spans := exporter.GetSpans()
	require.Len(t, spans, 1)
	require.Equal(t, "financerecurring.ListMerchantRules", spans[0].Name)
	require.Len(t, spans[0].Events, 1)
	require.NoError(t, provider.Shutdown(context.Background()))
}

type recurringRepositorySpy struct {
	recurringrepo.Repository
	matchCalls int
}

type merchantRuleRepositorySpy struct {
	recurringrepo.Repository
	current *recurringrepo.MerchantRule
	created recurringrepo.MerchantRuleInput
	updated recurringrepo.MerchantRuleInput
}

func (s *merchantRuleRepositorySpy) GetMerchantRule(context.Context, uint, string, string) (*recurringrepo.MerchantRule, error) {
	return s.current, nil
}

func (s *merchantRuleRepositorySpy) CreateMerchantRule(_ context.Context, _ uint, _ string, input recurringrepo.MerchantRuleInput) (*recurringrepo.MerchantRule, error) {
	s.created = input
	return &recurringrepo.MerchantRule{Priority: input.Priority}, nil
}

func (s *merchantRuleRepositorySpy) UpdateMerchantRule(_ context.Context, _ uint, _ string, _ string, input recurringrepo.MerchantRuleInput) (*recurringrepo.MerchantRule, error) {
	s.updated = input
	return &recurringrepo.MerchantRule{Priority: input.Priority}, nil
}

func (s *recurringRepositorySpy) MatchMerchantCategory(context.Context, uint, string, string) (*recurringrepo.CategoryMatch, error) {
	s.matchCalls++
	return &recurringrepo.CategoryMatch{RuleID: "rule", CategoryID: "category"}, nil
}

type recurringServiceSpy struct {
	Service
	err error
}

func (s *recurringServiceSpy) ListMerchantRules(context.Context, uint, string) ([]recurringrepo.MerchantRule, error) {
	return nil, s.err
}

type logBuffer struct {
	data []byte
}

func (b *logBuffer) Write(value []byte) (int, error) {
	b.data = append(b.data, value...)
	return len(value), nil
}

func (b *logBuffer) String() string { return string(b.data) }
