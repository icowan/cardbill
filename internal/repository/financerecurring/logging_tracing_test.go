package financerecurring

import (
	"bytes"
	"context"
	"testing"

	"github.com/go-kit/log"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestRepositoryLoggingAndTracingCoverRuleMethods(t *testing.T) {
	f := newRecurringFixture(t, 1)
	ctx := context.Background()

	var output bytes.Buffer
	logged := NewLogging(log.NewLogfmtLogger(&output))(f.repo)
	_, err := logged.ListMerchantRules(ctx, f.owner, f.book.PublicID)
	require.NoError(t, err)
	_, err = logged.GetMerchantRule(ctx, f.owner, f.book.PublicID, "missing")
	require.Error(t, err)
	logOutput := output.String()
	require.Contains(t, logOutput, "repository=financerecurring")
	require.Contains(t, logOutput, "method=ListMerchantRules")
	require.Contains(t, logOutput, "method=GetMerchantRule")
	require.Contains(t, logOutput, "accountId=")
	require.Contains(t, logOutput, "bookId="+f.book.PublicID)

	exporter := tracetest.NewInMemoryExporter()
	provider := trace.NewTracerProvider(trace.WithSyncer(exporter))
	traced := NewTracing(provider.Tracer("financerecurring-test"))(f.repo)
	_, err = traced.ListMerchantRules(ctx, f.owner, f.book.PublicID)
	require.NoError(t, err)
	_, err = traced.GetMerchantRule(ctx, f.owner, f.book.PublicID, "missing")
	require.Error(t, err)
	require.NoError(t, provider.ForceFlush(ctx))
	spans := exporter.GetSpans()
	require.Len(t, spans, 2)
	require.ElementsMatch(t, []string{
		"repository.financerecurring.ListMerchantRules",
		"repository.financerecurring.GetMerchantRule",
	}, []string{spans[0].Name, spans[1].Name})
	require.Len(t, spans[1].Events, 1)
	require.NoError(t, provider.Shutdown(ctx))
}
