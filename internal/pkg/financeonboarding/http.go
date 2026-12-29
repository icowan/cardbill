package financeonboarding

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
)

func RegisterRoutes(r *mux.Router, endpoints Endpoints, auth func(http.Handler) http.Handler) {
	options := []kithttp.ServerOption{kithttp.ServerErrorEncoder(encode.FinanceErrorEncoder)}
	r.Handle("/onboarding/complete", auth(kithttp.NewServer(endpoints.Complete, decodeComplete, encode.FinanceJSONResponse, options...))).Methods(http.MethodPut)
}

func decodeComplete(_ context.Context, request *http.Request) (interface{}, error) {
	body, err := io.ReadAll(io.LimitReader(request.Body, 1<<20))
	if err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求体读取失败")
	}
	var payload CompleteRequest
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	sum := sha256.Sum256(body)
	return completeRequest{Key: request.Header.Get("Idempotency-Key"), BodyHash: hex.EncodeToString(sum[:]), Payload: payload}, nil
}
