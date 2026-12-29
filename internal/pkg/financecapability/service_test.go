package financecapability

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetReturnsConfiguredCapabilities(t *testing.T) {
	response, err := NewService(Availability{
		Recognition: true,
		ImportCSV:   true,
		ImportXLSX:  true,
		ImportPDF:   true,
		Rules:       true,
		Recurring:   true,
		Timeline:    true,
		Privacy:     true,
		DataExport:  true,
	}).Get(context.Background())
	require.NoError(t, err)
	require.True(t, response.PaymentSourceSelection)
	require.True(t, response.RepaymentReversal)
	require.True(t, response.LedgerSummary)
	require.True(t, response.Recognition.Enabled)
	require.Equal(t, int64(10<<20), response.Recognition.MaxUploadBytes)
	require.Equal(t, 2, response.Recognition.SchemaVersion)
	require.Equal(t, []string{"expense", "income", "transfer", "repayment", "refund"}, response.Recognition.SupportedKinds)
	require.True(t, response.Recognition.JobInbox)
	require.True(t, response.Recognition.ReferenceMatching)
	require.True(t, response.Recognition.CategorySuggestions)
	require.True(t, response.Import.CSV)
	require.True(t, response.Import.XLSX)
	require.True(t, response.Import.PDF)
	require.True(t, response.Rules)
	require.True(t, response.Recurring)
	require.True(t, response.Timeline)
	require.True(t, response.Privacy)
	require.True(t, response.DataExport)
	require.False(t, response.Pro)
}

func TestGetKeepsUnavailableCapabilitiesDisabled(t *testing.T) {
	response, err := NewService(Availability{}).Get(context.Background())
	require.NoError(t, err)
	require.False(t, response.Recognition.Enabled)
	require.Equal(t, 2, response.Recognition.SchemaVersion)
	require.Equal(t, []string{"expense", "income", "transfer", "repayment", "refund"}, response.Recognition.SupportedKinds)
	require.False(t, response.Recognition.JobInbox)
	require.False(t, response.Recognition.ReferenceMatching)
	require.False(t, response.Recognition.CategorySuggestions)
	require.False(t, response.Import.CSV)
	require.False(t, response.Import.XLSX)
	require.False(t, response.Import.PDF)
	require.False(t, response.Recurring)
	require.False(t, response.Pro)
}
