package financeimport

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestParserWeChatCSVWithPreamble(t *testing.T) {
	data := []byte("微信支付账单\n记账时间: 2024-01\n交易时间,交易类型,交易对方,商品,收/支,金额(元),支付方式,交易单号\n2024-01-02 03:04:05,商户消费,便利店,早餐,支出,12.34,零钱,wx-1\n")
	result, err := newParser(DefaultLimits()).parse(context.Background(), data, "text/csv", SourceAuto, Mapping{}, testBook(), false, nil)
	require.NoError(t, err)
	require.Equal(t, SourceWeChat, result.DetectedSource)
	require.Len(t, result.Rows, 1)
	require.Empty(t, result.Errors)
	require.Equal(t, int64(1234), result.Rows[0].AmountFen)
	require.Equal(t, KindExpense, result.Rows[0].Kind)
	require.Equal(t, "wx-1", result.Rows[0].ExternalID)
	require.Equal(t, "2024-01-01T19:04:05Z", result.Rows[0].OccurredAt.Format(time.RFC3339))
}

func TestParserAlipayCSV(t *testing.T) {
	data := []byte("支付宝交易记录\n交易创建时间,交易对方,商品说明,收/支,金额,交易订单号\n2024/02/03 10:20:00,公司,工资,收入,100.00,ali-1\n")
	result, err := newParser(DefaultLimits()).parse(context.Background(), data, "text/csv", SourceAuto, Mapping{}, testBook(), false, nil)
	require.NoError(t, err)
	require.Equal(t, SourceAlipay, result.DetectedSource)
	require.Len(t, result.Rows, 1)
	require.Equal(t, int64(10000), result.Rows[0].AmountFen)
	require.Equal(t, KindIncome, result.Rows[0].Kind)
}

func TestParserGenericSignedAndDualColumns(t *testing.T) {
	parser := newParser(DefaultLimits())
	result, err := parser.parse(context.Background(), []byte("发生时间,金额,商户,说明,外部号\n2024-03-01 08:00:00,-12.30,早餐店,早餐,x-1\n"), "text/csv", SourceGeneric, Mapping{
		OccurredAtColumn:   "发生时间",
		SignedAmountColumn: "金额",
		MerchantColumn:     "商户",
		DescriptionColumn:  "说明",
		ExternalIDColumn:   "外部号",
	}, testBook(), false, nil)
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	require.Equal(t, int64(1230), result.Rows[0].AmountFen)
	require.Equal(t, KindExpense, result.Rows[0].Kind)

	result, err = parser.parse(context.Background(), []byte("date,income,outcome\n2024-03-01 08:00:00,100,\n2024-03-02 08:00:00,,5.25\n"), "text/csv", SourceGeneric, Mapping{
		OccurredAtColumn: "date",
		IncomeColumn:     "income",
		OutcomeColumn:    "outcome",
		AmountUnit:       AmountUnitYuan,
	}, testBook(), false, nil)
	require.NoError(t, err)
	require.Len(t, result.Rows, 2)
	require.Equal(t, int64(10000), result.Rows[0].AmountFen)
	require.Equal(t, KindIncome, result.Rows[0].Kind)
	require.Equal(t, int64(525), result.Rows[1].AmountFen)
	require.Equal(t, KindExpense, result.Rows[1].Kind)
}

func TestParserCurrencyAndRowErrors(t *testing.T) {
	result, err := newParser(DefaultLimits()).parse(context.Background(), []byte("date,amount,currency\n2024-03-01 08:00:00,1.00,USD\n2024-03-02 08:00:00,nope,CNY\n"), "text/csv", SourceGeneric, Mapping{
		OccurredAtColumn:   "date",
		SignedAmountColumn: "amount",
		CurrencyColumn:     "currency",
	}, testBook(), false, nil)
	require.NoError(t, err)
	require.Len(t, result.Rows, 0)
	require.Len(t, result.Errors, 2)
	require.Equal(t, "currency_mismatch", result.Errors[0].Code)
	require.Equal(t, "invalid_amount", result.Errors[1].Code)
}

func TestParserBoundsExternalIDStoredInDurableState(t *testing.T) {
	data := []byte("date,amount,external\n2024-03-01 08:00:00,1.00," + strings.Repeat("x", MaxExternalIDBytes+1) + "\n")
	result, err := newParser(DefaultLimits()).parse(context.Background(), data, "text/csv", SourceGeneric, Mapping{
		OccurredAtColumn:   "date",
		SignedAmountColumn: "amount",
		ExternalIDColumn:   "external",
	}, testBook(), false, nil)
	require.NoError(t, err)
	require.Empty(t, result.Rows)
	require.Len(t, result.Errors, 1)
	require.Equal(t, "external_id_too_long", result.Errors[0].Code)
}

func TestParserXLSXUsesMappingAndLimits(t *testing.T) {
	file := excelize.NewFile()
	defer file.Close()
	require.NoError(t, file.SetCellValue("Sheet1", "A1", "occurred"))
	require.NoError(t, file.SetCellValue("Sheet1", "B1", "signed"))
	require.NoError(t, file.SetCellValue("Sheet1", "C1", "merchant"))
	require.NoError(t, file.SetCellValue("Sheet1", "A2", "2024-04-01 12:00:00"))
	require.NoError(t, file.SetCellValue("Sheet1", "B2", "8.88"))
	require.NoError(t, file.SetCellValue("Sheet1", "C2", "coffee"))
	require.NoError(t, file.SetCellValue("Sheet1", "A3", "2024-04-02 12:00:00"))
	require.NoError(t, file.SetCellValue("Sheet1", "B3", "1.00"))
	require.NoError(t, file.SetCellValue("Sheet1", "C3", "tea"))
	var buffer bytes.Buffer
	require.NoError(t, file.Write(&buffer))
	result, err := newParser(DefaultLimits()).parse(context.Background(), buffer.Bytes(), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", SourceGeneric, Mapping{
		OccurredAtColumn:   "occurred",
		SignedAmountColumn: "signed",
		MerchantColumn:     "merchant",
	}, testBook(), false, nil)
	require.NoError(t, err)
	require.Len(t, result.Rows, 2)
	require.Equal(t, int64(888), result.Rows[0].AmountFen)

	limits := DefaultLimits()
	limits.MaxRows = 1
	_, err = newParser(limits).parse(context.Background(), buffer.Bytes(), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", SourceGeneric, Mapping{
		OccurredAtColumn:   "occurred",
		SignedAmountColumn: "signed",
	}, testBook(), false, nil)
	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestParserPDFRequiresInjectedRecognition(t *testing.T) {
	p := newParser(DefaultLimits())
	_, err := p.parse(context.Background(), []byte("%PDF-1.7"), "application/pdf", SourceAuto, Mapping{}, testBook(), false, nil)
	require.ErrorIs(t, err, ErrFeatureUnavailable)

	result, err := p.parse(context.Background(), []byte("%PDF-1.7"), "application/pdf", SourceAuto, Mapping{}, testBook(), true, recognitionStub{})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
}

func TestBuildFingerprintNormalizesDescriptionAndMinute(t *testing.T) {
	first := ParsedRow{Merchant: "Coffee, Shop", Description: "早餐", AmountFen: 100, OccurredAt: time.Date(2024, 1, 2, 3, 4, 59, 0, time.UTC)}
	second := ParsedRow{Merchant: " coffee shop ", Description: "早餐", AmountFen: 100, OccurredAt: time.Date(2024, 1, 2, 3, 4, 1, 0, time.UTC)}
	require.Equal(t, BuildFingerprint("book", first), BuildFingerprint("book", second))
}

type recognitionStub struct{}

func (recognitionStub) Parse(context.Context, RecognitionInput) (*ParseResult, error) {
	return &ParseResult{Rows: []ParsedRow{{RowNumber: 1, Merchant: "pdf merchant", AmountFen: 100, Kind: KindExpense, OccurredAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)}}, TotalRows: 1}, nil
}

func testBook() BookSettings {
	return BookSettings{InternalID: 1, PublicID: "book-1", Timezone: "Asia/Shanghai", Currency: "CNY"}
}

func TestParseMoneyRejectsNonExactFen(t *testing.T) {
	_, err := parseMoney("1.001", AmountUnitYuan)
	require.Error(t, err)
	_, err = parseMoney("1.01", AmountUnitFen)
	require.Error(t, err)
	require.False(t, errors.Is(err, context.Canceled))
}
