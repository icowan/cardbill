package financeimport

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/xuri/excelize/v2"
)

type parser struct {
	limits Limits
}

func newParser(limits Limits) *parser {
	if limits.MaxBytes <= 0 || limits.MaxRows <= 0 || limits.MaxColumns <= 0 || limits.MaxCellBytes <= 0 || limits.Timeout <= 0 {
		limits = DefaultLimits()
	}
	return &parser{limits: limits}
}

func (p *parser) parse(ctx context.Context, data []byte, mimeType string, source Source, mapping Mapping, book BookSettings, recognitionEnabled bool, recognition RecognitionParser) (*ParseResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if int64(len(data)) > p.limits.MaxBytes {
		return nil, fmt.Errorf("%w: file size limit", ErrInvalidInput)
	}
	parseCtx, cancel := context.WithTimeout(ctx, p.limits.Timeout)
	defer cancel()

	mediaType, _, err := mime.ParseMediaType(strings.TrimSpace(mimeType))
	if err != nil {
		return nil, ErrUnsupportedFormat
	}
	mediaType = strings.ToLower(mediaType)
	if mediaType == "application/pdf" {
		if !recognitionEnabled || recognition == nil {
			return nil, ErrFeatureUnavailable
		}
		result, err := recognition.Parse(parseCtx, RecognitionInput{MIMEType: mediaType, Data: append([]byte(nil), data...), Book: book})
		if err != nil {
			if errors.Is(parseCtx.Err(), context.DeadlineExceeded) {
				return nil, ErrParseTimeout
			}
			return nil, err
		}
		if err := parseCtx.Err(); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				return nil, ErrParseTimeout
			}
			return nil, err
		}
		return normalizeRecognitionResult(result, source, book), nil
	}

	var table tableData
	switch mediaType {
	case "text/csv":
		table, err = p.readCSV(parseCtx, data, mapping)
	case "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
		table, err = p.readXLSX(parseCtx, data)
	default:
		return nil, ErrUnsupportedFormat
	}
	if err != nil {
		if errors.Is(parseCtx.Err(), context.DeadlineExceeded) {
			return nil, ErrParseTimeout
		}
		return nil, err
	}
	result, err := p.mapTable(parseCtx, table, source, mapping, book)
	if err != nil {
		if errors.Is(parseCtx.Err(), context.DeadlineExceeded) {
			return nil, ErrParseTimeout
		}
		return nil, err
	}
	if err := parseCtx.Err(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, ErrParseTimeout
		}
		return nil, err
	}
	return result, nil
}

type tableData struct {
	Header []string
	Rows   []tableRow
}

type tableRow struct {
	Number int
	Cells  []string
}

func (p *parser) readCSV(ctx context.Context, data []byte, mapping Mapping) (tableData, error) {
	comma, err := csvDelimiter(mapping.Delimiter)
	if err != nil {
		return tableData{}, err
	}
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = comma
	reader.FieldsPerRecord = -1
	reader.ReuseRecord = false
	reader.LazyQuotes = false
	var rows []tableRow
	for number := 1; ; number++ {
		if err := ctx.Err(); err != nil {
			return tableData{}, err
		}
		cells, readErr := reader.Read()
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return tableData{}, fmt.Errorf("%w: malformed csv", ErrInvalidInput)
		}
		if len(cells) > p.limits.MaxColumns {
			return tableData{}, fmt.Errorf("%w: column limit", ErrInvalidInput)
		}
		for _, cell := range cells {
			if len(cell) > p.limits.MaxCellBytes {
				return tableData{}, fmt.Errorf("%w: cell limit", ErrInvalidInput)
			}
		}
		rows = append(rows, tableRow{Number: number, Cells: cells})
		if len(rows) > p.limits.MaxRows+1 {
			return tableData{}, fmt.Errorf("%w: row limit", ErrInvalidInput)
		}
	}
	return headerTable(rows), nil
}

func (p *parser) readXLSX(ctx context.Context, data []byte) (tableData, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return tableData{}, fmt.Errorf("%w: invalid xlsx archive", ErrInvalidInput)
	}
	if len(reader.File) == 0 || len(reader.File) > p.limits.MaxXLSXEntries {
		return tableData{}, fmt.Errorf("%w: xlsx entry limit", ErrInvalidInput)
	}
	var uncompressed uint64
	for _, entry := range reader.File {
		if entry.UncompressedSize64 > p.limits.MaxXLSXUncompressedBytes || math.MaxUint64-uncompressed < entry.UncompressedSize64 {
			return tableData{}, fmt.Errorf("%w: xlsx resource limit", ErrInvalidInput)
		}
		uncompressed += entry.UncompressedSize64
		if uncompressed > p.limits.MaxXLSXUncompressedBytes {
			return tableData{}, fmt.Errorf("%w: xlsx resource limit", ErrInvalidInput)
		}
	}
	file, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return tableData{}, fmt.Errorf("%w: invalid xlsx workbook", ErrInvalidInput)
	}
	defer file.Close()
	sheets := file.GetSheetList()
	if len(sheets) == 0 {
		return tableData{}, fmt.Errorf("%w: xlsx has no sheets", ErrInvalidInput)
	}
	rows, err := file.Rows(sheets[0])
	if err != nil {
		return tableData{}, fmt.Errorf("%w: cannot read xlsx sheet", ErrInvalidInput)
	}
	defer rows.Close()
	var tableRows []tableRow
	number := 0
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return tableData{}, err
		}
		number++
		cells, err := rows.Columns()
		if err != nil {
			return tableData{}, fmt.Errorf("%w: invalid xlsx row", ErrInvalidInput)
		}
		if len(cells) > p.limits.MaxColumns {
			return tableData{}, fmt.Errorf("%w: column limit", ErrInvalidInput)
		}
		for _, cell := range cells {
			if len(cell) > p.limits.MaxCellBytes {
				return tableData{}, fmt.Errorf("%w: cell limit", ErrInvalidInput)
			}
		}
		tableRows = append(tableRows, tableRow{Number: number, Cells: cells})
		if len(tableRows) > p.limits.MaxRows+1 {
			return tableData{}, fmt.Errorf("%w: row limit", ErrInvalidInput)
		}
	}
	if err := rows.Error(); err != nil {
		return tableData{}, fmt.Errorf("%w: invalid xlsx rows", ErrInvalidInput)
	}
	return headerTable(tableRows), nil
}

func headerTable(rows []tableRow) tableData {
	for index, row := range rows {
		if !hasNonEmptyCell(row.Cells) {
			continue
		}
		if detected := detectFixedSource(row.Cells); detected == SourceWeChat || detected == SourceAlipay {
			header := make([]string, len(row.Cells))
			copy(header, row.Cells)
			return tableData{Header: header, Rows: append([]tableRow(nil), rows[index+1:]...)}
		}
	}
	for index, row := range rows {
		if !hasNonEmptyCell(row.Cells) {
			continue
		}
		header := make([]string, len(row.Cells))
		copy(header, row.Cells)
		return tableData{Header: header, Rows: append([]tableRow(nil), rows[index+1:]...)}
	}
	return tableData{}
}

func (p *parser) mapTable(ctx context.Context, table tableData, requestedSource Source, mapping Mapping, book BookSettings) (*ParseResult, error) {
	if len(table.Header) == 0 {
		return nil, fmt.Errorf("%w: header is missing", ErrInvalidInput)
	}
	source, mapped, err := fixedMapping(table.Header, requestedSource, mapping)
	if err != nil {
		return nil, err
	}
	if source == SourceAuto {
		source = SourceGeneric
	}
	columns, err := resolveMapping(table.Header, mapped, source)
	if err != nil {
		return nil, err
	}
	location, err := bookLocation(book.Timezone)
	if err != nil {
		return nil, err
	}
	result := &ParseResult{DetectedSource: source, TotalRows: len(table.Rows)}
	for _, row := range table.Rows {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !hasNonEmptyCell(row.Cells) {
			result.Errors = append(result.Errors, rowError(row.Number, "row", "empty_row", "行为空"))
			continue
		}
		parsed, rowErr := parseTableRow(row, columns, mapped, source, location, book)
		if rowErr != nil {
			result.Errors = append(result.Errors, *rowErr)
			continue
		}
		result.Rows = append(result.Rows, parsed)
	}
	return result, nil
}

type resolvedColumns struct {
	OccurredAt  int
	Signed      int
	Income      int
	Outcome     int
	Merchant    int
	Description int
	ExternalID  int
	Account     int
	Category    int
	Currency    int
	Direction   int
}

func fixedMapping(header []string, source Source, mapping Mapping) (Source, Mapping, error) {
	source = normalizeSource(source)
	if source == SourceAuto {
		source = detectFixedSource(header)
	}
	switch source {
	case SourceWeChat:
		return source, fixedMappingFor(header, wechatAliases), nil
	case SourceAlipay:
		return source, fixedMappingFor(header, alipayAliases), nil
	case SourceGeneric:
		return source, mapping, nil
	default:
		return "", Mapping{}, fmt.Errorf("%w: source", ErrInvalidInput)
	}
}

type fixedAliases struct {
	occurredAt, signedAmount, direction, merchant, description, externalID []string
}

var wechatAliases = fixedAliases{
	occurredAt:   []string{"交易时间", "交易时间(时分秒)"},
	signedAmount: []string{"金额(元)", "金额"},
	direction:    []string{"收/支", "收支"},
	merchant:     []string{"交易对方"},
	description:  []string{"商品", "商品说明", "备注"},
	externalID:   []string{"交易单号", "商户单号"},
}

var alipayAliases = fixedAliases{
	occurredAt:   []string{"交易创建时间", "交易时间"},
	signedAmount: []string{"金额"},
	direction:    []string{"收/支", "收支"},
	merchant:     []string{"交易对方"},
	description:  []string{"商品说明", "商品", "备注"},
	externalID:   []string{"交易订单号", "商家订单号", "交易单号"},
}

func detectFixedSource(header []string) Source {
	if findAlias(header, wechatAliases.occurredAt) >= 0 && findAlias(header, []string{"金额(元)"}) >= 0 {
		return SourceWeChat
	}
	if findAlias(header, alipayAliases.occurredAt) >= 0 && findAlias(header, alipayAliases.externalID) >= 0 {
		return SourceAlipay
	}
	return SourceGeneric
}

func fixedMappingFor(header []string, aliases fixedAliases) Mapping {
	return Mapping{
		OccurredAtColumn:   headerName(header, aliases.occurredAt),
		SignedAmountColumn: headerName(header, aliases.signedAmount),
		DirectionColumn:    headerName(header, aliases.direction),
		MerchantColumn:     headerName(header, aliases.merchant),
		DescriptionColumn:  headerName(header, aliases.description),
		ExternalIDColumn:   headerName(header, aliases.externalID),
		AmountUnit:         AmountUnitYuan,
	}
}

func resolveMapping(header []string, mapping Mapping, source Source) (resolvedColumns, error) {
	columns := resolvedColumns{OccurredAt: -1, Signed: -1, Income: -1, Outcome: -1, Merchant: -1, Description: -1, ExternalID: -1, Account: -1, Category: -1, Currency: -1, Direction: -1}
	var err error
	columns.OccurredAt, err = requiredColumn(header, mapping.OccurredAtColumn)
	if err != nil {
		return columns, fmt.Errorf("%w: occurredAt mapping", ErrInvalidInput)
	}
	columns.Signed = optionalColumn(header, mapping.SignedAmountColumn)
	columns.Income = optionalColumn(header, mapping.IncomeColumn)
	columns.Outcome = optionalColumn(header, mapping.OutcomeColumn)
	if columns.Signed < 0 && (columns.Income < 0 || columns.Outcome < 0) {
		return columns, fmt.Errorf("%w: amount mapping", ErrInvalidInput)
	}
	if columns.Signed >= 0 && columns.Income >= 0 && columns.Outcome >= 0 {
		return columns, fmt.Errorf("%w: multiple amount mappings", ErrInvalidInput)
	}
	columns.Merchant = optionalColumn(header, mapping.MerchantColumn)
	columns.Description = optionalColumn(header, mapping.DescriptionColumn)
	columns.ExternalID = optionalColumn(header, mapping.ExternalIDColumn)
	columns.Account = optionalColumn(header, mapping.AccountColumn)
	columns.Category = optionalColumn(header, mapping.CategoryColumn)
	columns.Currency = optionalColumn(header, mapping.CurrencyColumn)
	columns.Direction = optionalColumn(header, mapping.DirectionColumn)
	if source == SourceWeChat || source == SourceAlipay {
		if columns.Direction < 0 || columns.Signed < 0 {
			return columns, fmt.Errorf("%w: fixed adapter columns", ErrInvalidInput)
		}
	}
	return columns, nil
}

func parseTableRow(row tableRow, columns resolvedColumns, mapping Mapping, source Source, location *time.Location, book BookSettings) (ParsedRow, *RowError) {
	cell := func(index int) string {
		if index < 0 || index >= len(row.Cells) {
			return ""
		}
		return strings.TrimSpace(strings.TrimPrefix(row.Cells[index], "\ufeff"))
	}
	occurred, err := parseOccurredAt(cell(columns.OccurredAt), location)
	if err != nil {
		err := rowError(row.Number, "occurredAt", "invalid_time", "发生时间无效")
		return ParsedRow{}, &err
	}
	unit := normalizeAmountUnit(mapping.AmountUnit)
	if unit == "" {
		unit = AmountUnitYuan
	}
	if unit != AmountUnitYuan && unit != AmountUnitFen {
		err := rowError(row.Number, "amount", "invalid_unit", "金额单位无效")
		return ParsedRow{}, &err
	}
	amount, kind, err := parseAmount(cell(columns.Signed), cell(columns.Income), cell(columns.Outcome), cell(columns.Direction), columns.Signed >= 0, source, unit)
	if err != nil {
		err := rowError(row.Number, "amount", amountErrorCode(err), "金额无效")
		return ParsedRow{}, &err
	}
	rowCurrency := cell(columns.Currency)
	if rowCurrency == "" {
		rowCurrency = mapping.SourceCurrency
	}
	rowCurrency = normalizeCurrency(rowCurrency)
	bookCurrency := normalizeCurrency(book.Currency)
	if bookCurrency == "" {
		bookCurrency = "CNY"
	}
	if rowCurrency != "" && rowCurrency != bookCurrency {
		err := rowError(row.Number, "currency", "currency_mismatch", "行币种与账本币种不一致")
		return ParsedRow{}, &err
	}
	merchant := cell(columns.Merchant)
	description := cell(columns.Description)
	if merchant == "" {
		merchant = description
	}
	if merchant == "" {
		merchant = "账单导入"
	}
	if len(merchant) > 128 || len(description) > 512 {
		err := rowError(row.Number, "description", "text_too_long", "摘要过长")
		return ParsedRow{}, &err
	}
	externalID := cell(columns.ExternalID)
	if len(externalID) > MaxExternalIDBytes {
		err := rowError(row.Number, "externalId", "external_id_too_long", "外部单号过长")
		return ParsedRow{}, &err
	}
	return ParsedRow{
		RowNumber:        row.Number,
		Source:           source,
		ExternalID:       externalID,
		Merchant:         merchant,
		Description:      description,
		AmountFen:        amount,
		Kind:             kind,
		OccurredAt:       occurred,
		AccountPublicID:  cell(columns.Account),
		CategoryPublicID: cell(columns.Category),
		Currency:         rowCurrency,
	}, nil
}

func parseAmount(signed, income, outcome, direction string, hasSigned bool, source Source, unit string) (int64, string, error) {
	if hasSigned {
		value, err := parseMoney(signed, unit)
		if err != nil {
			return 0, "", err
		}
		if value == 0 {
			return 0, "", errors.New("zero amount")
		}
		if source == SourceWeChat || source == SourceAlipay {
			direction = normalizeDirection(direction)
			switch direction {
			case "expense":
				if value < 0 {
					value = -value
				}
				return value, KindExpense, nil
			case "income":
				if value < 0 {
					value = -value
				}
				return value, KindIncome, nil
			default:
				return 0, "", errors.New("invalid direction")
			}
		}
		if value < 0 {
			return -value, KindExpense, nil
		}
		return value, KindIncome, nil
	}
	incomeValue, err := parseOptionalMoney(income, unit)
	if err != nil {
		return 0, "", err
	}
	outcomeValue, err := parseOptionalMoney(outcome, unit)
	if err != nil {
		return 0, "", err
	}
	if incomeValue < 0 || outcomeValue < 0 || (incomeValue != 0 && outcomeValue != 0) {
		return 0, "", errors.New("invalid income outcome")
	}
	if incomeValue > 0 {
		return incomeValue, KindIncome, nil
	}
	if outcomeValue > 0 {
		return outcomeValue, KindExpense, nil
	}
	return 0, "", errors.New("zero amount")
}

func parseOptionalMoney(value, unit string) (int64, error) {
	if strings.TrimSpace(value) == "" {
		return 0, nil
	}
	return parseMoney(value, unit)
}

func parseMoney(value, unit string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, errors.New("empty amount")
	}
	negative := false
	if strings.HasPrefix(value, "(") && strings.HasSuffix(value, ")") {
		negative = true
		value = strings.TrimSpace(value[1 : len(value)-1])
	}
	if strings.HasPrefix(value, "+") {
		value = strings.TrimSpace(value[1:])
	} else if strings.HasPrefix(value, "-") {
		negative = !negative
		value = strings.TrimSpace(value[1:])
	}
	value = strings.NewReplacer(",", "", "¥", "", "￥", "", "$", "", "CNY", "", "RMB", "").Replace(value)
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, errors.New("empty amount")
	}
	whole, fraction := value, ""
	if dot := strings.IndexByte(value, '.'); dot >= 0 {
		if strings.IndexByte(value[dot+1:], '.') >= 0 {
			return 0, errors.New("invalid decimal")
		}
		whole, fraction = value[:dot], value[dot+1:]
	}
	if whole == "" {
		whole = "0"
	}
	if !allDigits(whole) || (fraction != "" && !allDigits(fraction)) {
		return 0, errors.New("invalid digits")
	}
	if unit == AmountUnitFen {
		if fraction != "" && strings.Trim(fraction, "0") != "" {
			return 0, errors.New("fen has decimal")
		}
		fraction = ""
	}
	if unit == AmountUnitYuan && len(fraction) > 2 {
		return 0, errors.New("too many decimals")
	}
	for len(fraction) < 2 && unit == AmountUnitYuan {
		fraction += "0"
	}
	wholeValue, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || wholeValue < 0 {
		return 0, errors.New("amount overflow")
	}
	multiplier := int64(1)
	if unit == AmountUnitYuan {
		multiplier = 100
	}
	if wholeValue > math.MaxInt64/multiplier {
		return 0, errors.New("amount overflow")
	}
	amount := wholeValue * multiplier
	if fraction != "" {
		fractionValue, err := strconv.ParseInt(fraction, 10, 64)
		if err != nil || fractionValue > 99 || amount > math.MaxInt64-fractionValue {
			return 0, errors.New("amount overflow")
		}
		amount += fractionValue
	}
	if negative {
		if amount == math.MinInt64 {
			return 0, errors.New("amount overflow")
		}
		amount = -amount
	}
	return amount, nil
}

func normalizeRecognitionResult(result *ParseResult, source Source, book BookSettings) *ParseResult {
	if result == nil {
		return &ParseResult{DetectedSource: source}
	}
	if source == SourceAuto || source == "" {
		source = SourceGeneric
	}
	for index := range result.Rows {
		row := &result.Rows[index]
		if row.Source == "" {
			row.Source = source
		}
		if row.Currency == "" {
			row.Currency = normalizeCurrency(book.Currency)
		}
		row.OccurredAt = row.OccurredAt.UTC()
	}
	if result.DetectedSource == "" {
		result.DetectedSource = source
	}
	if result.TotalRows == 0 {
		result.TotalRows = len(result.Rows) + len(result.Errors)
	}
	return result
}

func parseOccurredAt(value string, location *time.Location) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, errors.New("empty time")
	}
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed.UTC(), nil
	}
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006/01/02 15:04:05",
		"2006-01-02 15:04",
		"2006/01/02 15:04",
		"2006-1-2 15:04:05",
		"2006/1/2 15:04:05",
		"2006-1-2 15:04",
		"2006/1/2 15:04",
		"2006年1月2日 15:04:05",
		"2006年1月2日 15:04",
	}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, value, location); err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Time{}, errors.New("invalid time")
}

func bookLocation(name string) (*time.Location, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return time.UTC, nil
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid book timezone", ErrInvalidInput)
	}
	return location, nil
}

func csvDelimiter(value string) (rune, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return ',', nil
	}
	runes := []rune(value)
	if len(runes) != 1 || runes[0] == '\r' || runes[0] == '\n' || runes[0] == 0 {
		return 0, fmt.Errorf("%w: delimiter", ErrInvalidInput)
	}
	return runes[0], nil
}

func normalizeSource(source Source) Source {
	switch strings.ToLower(strings.TrimSpace(string(source))) {
	case "", string(SourceAuto):
		return SourceAuto
	case string(SourceWeChat), "wechatpay", "weixin":
		return SourceWeChat
	case string(SourceAlipay), "ali":
		return SourceAlipay
	case string(SourceGeneric):
		return SourceGeneric
	default:
		return Source(source)
	}
}

func normalizeAmountUnit(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", AmountUnitYuan, "cny", "rmb", "元":
		return AmountUnitYuan
	case AmountUnitFen, "cent", "分":
		return AmountUnitFen
	default:
		return strings.ToLower(strings.TrimSpace(value))
	}
}

func normalizeCurrency(value string) string {
	value = strings.ToUpper(strings.TrimSpace(value))
	switch value {
	case "人民币", "RMB", "CNY", "¥", "￥":
		return "CNY"
	case "美元", "USD", "$":
		return "USD"
	case "港币", "HKD":
		return "HKD"
	default:
		return value
	}
}

func normalizeDirection(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "支出", "expense", "付款", "转出":
		return "expense"
	case "收入", "income", "收款", "转入":
		return "income"
	default:
		return ""
	}
}

func amountErrorCode(err error) string {
	if strings.Contains(err.Error(), "zero") {
		return "zero_amount"
	}
	if strings.Contains(err.Error(), "direction") {
		return "invalid_direction"
	}
	if strings.Contains(err.Error(), "income") {
		return "invalid_income_outcome"
	}
	return "invalid_amount"
}

func rowError(row int, field, code, message string) RowError {
	return RowError{Row: row, Field: field, Code: code, Message: message}
}

func requiredColumn(header []string, selector string) (int, error) {
	if index := optionalColumn(header, selector); index >= 0 {
		return index, nil
	}
	return -1, ErrInvalidInput
}

func optionalColumn(header []string, selector string) int {
	selector = strings.TrimSpace(strings.TrimPrefix(selector, "\ufeff"))
	if selector == "" {
		return -1
	}
	if number, err := strconv.Atoi(selector); err == nil && number > 0 {
		if number <= len(header) {
			return number - 1
		}
		return -1
	}
	if letterIndex, ok := columnLetters(selector); ok && letterIndex < len(header) {
		return letterIndex
	}
	normalized := normalizeHeader(selector)
	for index, value := range header {
		if normalizeHeader(value) == normalized {
			return index
		}
	}
	return -1
}

func columnLetters(value string) (int, bool) {
	value = strings.ToUpper(strings.TrimSpace(value))
	if value == "" {
		return 0, false
	}
	index := 0
	for _, char := range value {
		if char < 'A' || char > 'Z' {
			return 0, false
		}
		index = index*26 + int(char-'A'+1)
		if index > 16384 {
			return 0, false
		}
	}
	return index - 1, true
}

func headerName(header, aliases []string) string {
	index := findAlias(header, aliases)
	if index < 0 {
		return ""
	}
	return header[index]
}

func findAlias(header, aliases []string) int {
	for _, alias := range aliases {
		if index := optionalColumn(header, alias); index >= 0 {
			return index
		}
	}
	return -1
}

func normalizeHeader(value string) string {
	value = strings.TrimSpace(strings.TrimPrefix(value, "\ufeff"))
	value = strings.ReplaceAll(value, "（", "(")
	value = strings.ReplaceAll(value, "）", ")")
	value = strings.ReplaceAll(value, " ", "")
	value = strings.ToLower(value)
	return value
}

func hasNonEmptyCell(cells []string) bool {
	for _, cell := range cells {
		if strings.TrimSpace(cell) != "" {
			return true
		}
	}
	return false
}

func allDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func BuildFingerprint(bookID string, row ParsedRow) string {
	description := NormalizeDescription(row.Merchant + " " + row.Description)
	minute := row.OccurredAt.UTC().Truncate(time.Minute).Format(time.RFC3339)
	value := strings.Join([]string{bookID, minute, strconv.FormatInt(row.AmountFen, 10), description}, "\x00")
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func NormalizeDescription(value string) string {
	var builder strings.Builder
	space := false
	for _, char := range strings.ToLower(strings.TrimSpace(value)) {
		if unicode.IsSpace(char) || unicode.IsPunct(char) {
			space = builder.Len() > 0
			continue
		}
		if space {
			builder.WriteByte(' ')
			space = false
		}
		builder.WriteRune(char)
	}
	return strings.TrimSpace(builder.String())
}
