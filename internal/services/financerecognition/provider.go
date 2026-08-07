package financerecognition

import (
	"encoding/base64"
	"fmt"
	"mime"
	"net/url"
	"strings"
	"time"
)

func validateConfig(config Config) error {
	if !config.Enabled {
		return ErrFeatureUnavailable
	}
	if strings.TrimSpace(config.BaseURL) == "" || strings.TrimSpace(config.APIKey) == "" || strings.TrimSpace(config.Model) == "" {
		return fmt.Errorf("recognition provider configuration is incomplete")
	}
	if config.Timeout <= 0 {
		return fmt.Errorf("recognition provider timeout must be positive")
	}
	target, err := url.Parse(strings.TrimRight(strings.TrimSpace(config.BaseURL), "/"))
	if err != nil || target.Scheme == "" || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
		return fmt.Errorf("recognition provider base URL is invalid")
	}
	return nil
}

func contentParts(input Input) ([]contentPart, error) {
	text := strings.TrimSpace(input.Text)
	if text != "" {
		if len(input.Data) != 0 || strings.TrimSpace(input.DataURL) != "" {
			return nil, ErrInvalidSource
		}
		return []contentPart{{Type: "text", Text: text}}, nil
	}

	dataURL, err := sourceDataURL(input)
	if err != nil {
		return nil, err
	}
	mediaType, err := inputMediaType(input.MIMEType, dataURL)
	if err != nil {
		return nil, ErrInvalidSource
	}
	mediaType = strings.ToLower(mediaType)
	switch mediaType {
	case "image/png", "image/jpeg":
		return []contentPart{{Type: "image_url", ImageURL: &imageURL{URL: dataURL}}}, nil
	case "application/pdf":
		return []contentPart{{Type: "file", File: &filePart{Filename: "document.pdf", FileData: dataURL}}}, nil
	default:
		return nil, ErrInvalidSource
	}
}

func sourceDataURL(input Input) (string, error) {
	if dataURL := strings.TrimSpace(input.DataURL); dataURL != "" {
		if !strings.HasPrefix(dataURL, "data:") || !strings.Contains(dataURL, ",") {
			return "", ErrInvalidSource
		}
		return dataURL, nil
	}
	if len(input.Data) == 0 {
		return "", ErrInvalidSource
	}
	mediaType, _, err := mime.ParseMediaType(input.MIMEType)
	if err != nil || strings.TrimSpace(mediaType) == "" {
		return "", ErrInvalidSource
	}
	return "data:" + strings.ToLower(mediaType) + ";base64," + base64.StdEncoding.EncodeToString(input.Data), nil
}

func inputMediaType(declared, dataURL string) (string, error) {
	declaredType := ""
	if strings.TrimSpace(declared) != "" {
		mediaType, _, err := mime.ParseMediaType(declared)
		if err != nil || strings.TrimSpace(mediaType) == "" {
			return "", ErrInvalidSource
		}
		declaredType = strings.ToLower(strings.TrimSpace(mediaType))
	}
	dataType := ""
	if strings.HasPrefix(dataURL, "data:") {
		comma := strings.IndexByte(dataURL, ',')
		if comma <= len("data:") {
			return "", ErrInvalidSource
		}
		metadata := strings.TrimPrefix(dataURL[:comma], "data:")
		mediaTypeText := strings.TrimSpace(strings.SplitN(metadata, ";", 2)[0])
		mediaType, _, err := mime.ParseMediaType(mediaTypeText)
		if err != nil || strings.TrimSpace(mediaType) == "" {
			return "", ErrInvalidSource
		}
		dataType = strings.ToLower(strings.TrimSpace(mediaType))
	}
	if declaredType != "" && dataType != "" && declaredType != dataType {
		return "", ErrInvalidSource
	}
	if declaredType != "" {
		return declaredType, nil
	}
	if dataType != "" {
		return dataType, nil
	}
	return "", ErrInvalidSource
}

func validateCandidate(candidate rawCandidate) (Candidate, error) {
	merchant := strings.TrimSpace(candidate.Merchant)
	if merchant == "" || len(merchant) > 128 || candidate.AmountFen <= 0 || candidate.ConfidenceBPS < 0 || candidate.ConfidenceBPS > 10000 {
		return Candidate{}, ErrInvalidResponse
	}
	occurredAt, err := parseISOTime(candidate.OccurredAt)
	if err != nil {
		return Candidate{}, ErrInvalidResponse
	}
	note := strings.TrimSpace(candidate.Note)
	if len(note) > 512 || len(candidate.AccountPublicID) > 36 || len(candidate.CategoryPublicID) > 36 {
		return Candidate{}, ErrInvalidResponse
	}
	var duplicateOf *string
	if candidate.DuplicateOf != nil {
		value := strings.TrimSpace(*candidate.DuplicateOf)
		if value == "" || len(value) > 36 {
			return Candidate{}, ErrInvalidResponse
		}
		duplicateOf = &value
	}
	return Candidate{
		Merchant:         merchant,
		Note:             note,
		AmountFen:        candidate.AmountFen,
		OccurredAt:       occurredAt,
		AccountPublicID:  strings.TrimSpace(candidate.AccountPublicID),
		CategoryPublicID: strings.TrimSpace(candidate.CategoryPublicID),
		ConfidenceBPS:    candidate.ConfidenceBPS,
		DuplicateOf:      duplicateOf,
	}, nil
}

func parseISOTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, ErrInvalidResponse
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, ErrInvalidResponse
	}
	return parsed.UTC(), nil
}

type contentPart struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *imageURL `json:"image_url,omitempty"`
	File     *filePart `json:"file,omitempty"`
}

type imageURL struct {
	URL string `json:"url"`
}

type filePart struct {
	Filename string `json:"filename"`
	FileData string `json:"file_data"`
}

type rawCandidate struct {
	Merchant         string  `json:"merchant"`
	Note             string  `json:"note"`
	AmountFen        int64   `json:"amountFen"`
	OccurredAt       string  `json:"occurredAt"`
	AccountPublicID  string  `json:"accountPublicId"`
	CategoryPublicID string  `json:"categoryPublicId"`
	ConfidenceBPS    int     `json:"confidenceBps"`
	DuplicateOf      *string `json:"duplicateOf"`
}
