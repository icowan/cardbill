package financesession

import (
	"context"
	"encoding/json"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
)

func RegisterRoutes(r *mux.Router, e Endpoints, auth func(http.Handler) http.Handler, options ...kithttp.ServerOption) {
	options = append(options, kithttp.ServerErrorEncoder(encode.FinanceErrorEncoder))
	r.Handle("/session/wechat", kithttp.NewServer(e.Login, decodeLogin, encode.FinanceJSONResponse, options...)).Methods(http.MethodPost)
	r.Handle("/session/refresh", kithttp.NewServer(e.Refresh, decodeRefresh, encode.FinanceJSONResponse, options...)).Methods(http.MethodPost)
	r.Handle("/session/logout", auth(kithttp.NewServer(e.Logout, decodeLogout, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	r.Handle("/session", auth(kithttp.NewServer(e.Get, decodeEmpty, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/profile", auth(kithttp.NewServer(e.UpdateProfile, decodeProfile, encode.FinanceJSONResponse, options...))).Methods(http.MethodPut)
	r.Handle("/profile/privacy-consent", auth(kithttp.NewServer(e.UpdatePrivacyConsent, decodePrivacyConsent, encode.FinanceJSONResponse, options...))).Methods(http.MethodPut)
}
func decodeJSON[T any](_ context.Context, r *http.Request) (interface{}, error) {
	var v T
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return v, nil
}
func decodeLogin(ctx context.Context, r *http.Request) (interface{}, error) {
	return decodeJSON[LoginRequest](ctx, r)
}
func decodeRefresh(ctx context.Context, r *http.Request) (interface{}, error) {
	return decodeJSON[RefreshRequest](ctx, r)
}
func decodeLogout(ctx context.Context, r *http.Request) (interface{}, error) {
	return decodeJSON[LogoutRequest](ctx, r)
}
func decodeProfile(ctx context.Context, r *http.Request) (interface{}, error) {
	return decodeJSON[ProfileRequest](ctx, r)
}
func decodePrivacyConsent(ctx context.Context, r *http.Request) (interface{}, error) {
	return decodeJSON[PrivacyConsent](ctx, r)
}
func decodeEmpty(context.Context, *http.Request) (interface{}, error) { return struct{}{}, nil }
