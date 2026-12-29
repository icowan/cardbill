package financerecurring

import (
	"context"
	"encoding/json"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
)

// RegisterRoutes registers classification rules, recurring rules, and occurrence APIs.
func RegisterRoutes(r *mux.Router, endpoints Endpoints, auth func(http.Handler) http.Handler) {
	options := []kithttp.ServerOption{kithttp.ServerErrorEncoder(encode.FinanceErrorEncoder)}
	r.Handle("/books/{bookId}/category-rules", auth(kithttp.NewServer(endpoints.ListMerchantRules, decodeBook, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/category-rules", auth(kithttp.NewServer(endpoints.CreateMerchantRule, decodeMerchantRule, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	r.Handle("/books/{bookId}/category-rules/{ruleId}", auth(kithttp.NewServer(endpoints.GetMerchantRule, decodeRule, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/category-rules/{ruleId}", auth(kithttp.NewServer(endpoints.UpdateMerchantRule, decodeMerchantRuleUpdate, encode.FinanceJSONResponse, options...))).Methods(http.MethodPatch, http.MethodPut)
	r.Handle("/books/{bookId}/category-rules/{ruleId}", auth(kithttp.NewServer(endpoints.DeleteMerchantRule, decodeRule, encode.FinanceJSONResponse, options...))).Methods(http.MethodDelete)

	r.Handle("/books/{bookId}/recurring-rules", auth(kithttp.NewServer(endpoints.ListRecurringRules, decodeBook, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/recurring-rules", auth(kithttp.NewServer(endpoints.CreateRecurringRule, decodeRecurringRule, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	r.Handle("/books/{bookId}/recurring-rules/{ruleId}", auth(kithttp.NewServer(endpoints.GetRecurringRule, decodeRule, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/recurring-rules/{ruleId}", auth(kithttp.NewServer(endpoints.UpdateRecurringRule, decodeRecurringRule, encode.FinanceJSONResponse, options...))).Methods(http.MethodPatch, http.MethodPut)
	r.Handle("/books/{bookId}/recurring-rules/{ruleId}", auth(kithttp.NewServer(endpoints.DeleteRecurringRule, decodeRule, encode.FinanceJSONResponse, options...))).Methods(http.MethodDelete)

	r.Handle("/books/{bookId}/recurring-occurrences", auth(kithttp.NewServer(endpoints.ListOccurrences, decodeOccurrences, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/recurring-occurrences/{occurrenceId}", auth(kithttp.NewServer(endpoints.GetOccurrence, decodeOccurrence, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/recurring-occurrences/{occurrenceId}/confirm", auth(kithttp.NewServer(endpoints.ConfirmOccurrence, decodeOccurrence, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	r.Handle("/books/{bookId}/recurring-occurrences/{occurrenceId}/skip", auth(kithttp.NewServer(endpoints.SkipOccurrence, decodeOccurrence, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
}

func decodeBook(_ context.Context, request *http.Request) (interface{}, error) {
	return requestFromPath(request), nil
}

func decodeRule(_ context.Context, request *http.Request) (interface{}, error) {
	return requestFromPath(request), nil
}

func decodeOccurrence(_ context.Context, request *http.Request) (interface{}, error) {
	value := requestFromPath(request)
	value.OccurrenceID = mux.Vars(request)["occurrenceId"]
	return value, nil
}

func decodeOccurrences(_ context.Context, request *http.Request) (interface{}, error) {
	value := requestFromPath(request)
	value.Status = request.URL.Query().Get("status")
	return value, nil
}

func decodeMerchantRule(_ context.Context, request *http.Request) (interface{}, error) {
	var value MerchantRuleRequest
	if err := json.NewDecoder(request.Body).Decode(&value); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	result := requestFromPath(request)
	result.MerchantRule = value
	return result, nil
}

func decodeMerchantRuleUpdate(ctx context.Context, request *http.Request) (interface{}, error) {
	return decodeMerchantRule(ctx, request)
}

func decodeRecurringRule(_ context.Context, request *http.Request) (interface{}, error) {
	var value RecurringRuleRequest
	if err := json.NewDecoder(request.Body).Decode(&value); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	result := requestFromPath(request)
	result.RecurringRule = value
	return result, nil
}

func requestFromPath(httpRequest *http.Request) request {
	vars := mux.Vars(httpRequest)
	return request{BookID: vars["bookId"], RuleID: vars["ruleId"]}
}
