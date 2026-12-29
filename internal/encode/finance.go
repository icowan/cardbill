package encode

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

type FinanceErrorCode string

const (
	FinanceUnauthorized       FinanceErrorCode = "unauthorized"
	FinancePrivacyRequired    FinanceErrorCode = "privacy_required"
	FinanceForbidden          FinanceErrorCode = "forbidden"
	FinanceValidation         FinanceErrorCode = "validation"
	FinanceNotFound           FinanceErrorCode = "not_found"
	FinanceConflict           FinanceErrorCode = "conflict"
	FinanceQuotaExhausted     FinanceErrorCode = "quota_exhausted"
	FinanceFeatureUnavailable FinanceErrorCode = "feature_unavailable"
	FinanceInternal           FinanceErrorCode = "internal"
)

type FieldViolation struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type FinanceError struct {
	Code            FinanceErrorCode `json:"errorCode"`
	HTTPStatus      int              `json:"-"`
	Message         string           `json:"message"`
	Retryable       bool             `json:"retryable"`
	FieldViolations []FieldViolation `json:"fieldViolations,omitempty"`
	Cause           error            `json:"-"`
}

func (e *FinanceError) Error() string { return e.Message }
func (e *FinanceError) Unwrap() error { return e.Cause }

func NewFinanceError(code FinanceErrorCode, message string) *FinanceError {
	status := map[FinanceErrorCode]int{FinanceUnauthorized: http.StatusUnauthorized, FinancePrivacyRequired: http.StatusForbidden, FinanceForbidden: http.StatusForbidden, FinanceValidation: http.StatusBadRequest, FinanceNotFound: http.StatusNotFound, FinanceConflict: http.StatusConflict, FinanceQuotaExhausted: http.StatusTooManyRequests, FinanceFeatureUnavailable: http.StatusServiceUnavailable, FinanceInternal: http.StatusInternalServerError}[code]
	return &FinanceError{Code: code, HTTPStatus: status, Message: message, Retryable: code == FinanceInternal || code == FinanceFeatureUnavailable}
}

func AsFinanceError(err error) *FinanceError {
	var target *FinanceError
	if errors.As(err, &target) {
		return target
	}
	return &FinanceError{Code: FinanceInternal, HTTPStatus: http.StatusInternalServerError, Message: "服务暂时不可用", Retryable: true, Cause: err}
}

func FinanceJSONResponse(ctx context.Context, w http.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	traceID, _ := ctx.Value(FinanceTraceIDKey).(string)
	if traceID != "" {
		w.Header().Set("X-Trace-Id", traceID)
	}
	resp, ok := response.(Response)
	if !ok {
		resp = Response{Data: response}
	}
	if resp.Error == nil {
		resp.Success = true
		resp.Code = http.StatusOK
	} else {
		financeErr := AsFinanceError(resp.Error)
		resp.Success = false
		resp.Code = financeErr.HTTPStatus
		resp.Message = financeErr.Message
		resp.ErrorCode = string(financeErr.Code)
		resp.Retryable = financeErr.Retryable
		resp.FieldViolations = financeErr.FieldViolations
	}
	resp.TraceId = traceID
	w.WriteHeader(resp.Code)
	return json.NewEncoder(w).Encode(resp)
}

func FinanceErrorEncoder(ctx context.Context, err error, w http.ResponseWriter) {
	_ = FinanceJSONResponse(ctx, w, Response{Error: err})
}

type financeContextKey string

const FinanceTraceIDKey financeContextKey = "mingzhang-trace-id"
