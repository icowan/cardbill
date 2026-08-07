package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/golang-jwt/jwt/v4"
	"github.com/gorilla/mux"

	"github.com/icowan/cardbill/internal/encode"
	asdjwt "github.com/icowan/cardbill/internal/jwt"
)

// MakeHTTPHandler 创建 HTTP 处理器
func MakeHTTPHandler(s Service, dmw []endpoint.Middleware, opts []kithttp.ServerOption) http.Handler {
	eps := NewEndpoint(s, map[string][]endpoint.Middleware{
		"Auth": dmw,
	})

	r := mux.NewRouter()

	// 公开接口（无需认证）
	r.Handle("/login/password", kithttp.NewServer(
		eps.LoginByPasswordEndpoint,
		decodeLoginByPasswordRequest,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodPost, http.MethodOptions)

	r.Handle("/login/phone", kithttp.NewServer(
		eps.LoginByPhoneEndpoint,
		decodeLoginByPhoneRequest,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodPost, http.MethodOptions)

	r.Handle("/login/ldap", kithttp.NewServer(
		eps.LoginByLDAPEndpoint,
		decodeLoginByLDAPRequest,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodPost, http.MethodOptions)

	r.Handle("/sms/send", kithttp.NewServer(
		eps.SendSMSCodeEndpoint,
		decodeSendSMSCodeRequest,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodPost, http.MethodOptions)

	// 需要认证的接口
	r.Handle("/logout", kithttp.NewServer(
		eps.LogoutEndpoint,
		decodeLogoutRequest,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodPost, http.MethodOptions)

	r.Handle("/refresh", kithttp.NewServer(
		eps.RefreshTokenEndpoint,
		decodeRefreshTokenRequest,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodPost, http.MethodOptions)

	r.Handle("/me", kithttp.NewServer(
		eps.GetCurrentUserEndpoint,
		decodeGetCurrentUserRequest,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodGet, http.MethodOptions)

	r.Handle("/select-entry", kithttp.NewServer(
		eps.SelectEntryModeEndpoint,
		decodeSelectEntryModeRequest,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodPost, http.MethodOptions)

	r.Handle("/select-tenant", kithttp.NewServer(
		eps.SelectTenantEndpoint,
		decodeSelectTenantRequest,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodPost, http.MethodOptions)

	return r
}

// ========== 请求解码器 ==========

func decodeLoginByPasswordRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req loginByPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, encode.InvalidParams.Wrap(err)
	}
	if req.Username == "" || req.Password == "" {
		return nil, encode.InvalidParams.Error()
	}
	return req, nil
}

func decodeLoginByPhoneRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req loginByPhoneRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, encode.InvalidParams.Wrap(err)
	}
	if req.Phone == "" || req.Code == "" {
		return nil, encode.InvalidParams.Error()
	}
	return req, nil
}

func decodeLoginByLDAPRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req loginByLDAPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, encode.InvalidParams.Wrap(err)
	}
	if req.Username == "" || req.Password == "" {
		return nil, encode.InvalidParams.Error()
	}
	return req, nil
}

func decodeSendSMSCodeRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req sendSMSCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, encode.InvalidParams.Wrap(err)
	}
	if req.Phone == "" {
		return nil, encode.InvalidParams.Error()
	}
	return req, nil
}

func decodeLogoutRequest(_ context.Context, r *http.Request) (interface{}, error) {
	token := extractToken(r)
	claims, _ := extractClaims(r) // Claims may be nil if token is invalid, that's ok
	return logoutRequest{Token: token, Claims: claims}, nil
}

func decodeRefreshTokenRequest(ctx context.Context, r *http.Request) (interface{}, error) {
	claims, err := extractClaims(r)
	if err != nil {
		return nil, encode.ErrAuthNotLogin.Wrap(err)
	}
	return refreshTokenRequest{Claims: claims}, nil
}

func decodeGetCurrentUserRequest(ctx context.Context, r *http.Request) (interface{}, error) {
	claims, err := extractClaims(r)
	if err != nil {
		return nil, encode.ErrAuthNotLogin.Wrap(err)
	}
	return getCurrentUserRequest{Claims: claims}, nil
}

func decodeSelectEntryModeRequest(ctx context.Context, r *http.Request) (interface{}, error) {
	claims, err := extractClaims(r)
	if err != nil {
		return nil, encode.ErrAuthNotLogin.Wrap(err)
	}

	var body struct {
		Mode           string `json:"mode"`
		PublicTenantID string `json:"publicTenantId,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, encode.InvalidParams.Wrap(err)
	}
	if body.Mode == "" {
		return nil, encode.InvalidParams.Error()
	}

	return selectEntryModeRequest{
		Claims:         claims,
		Mode:           body.Mode,
		PublicTenantID: body.PublicTenantID,
	}, nil
}

func decodeSelectTenantRequest(ctx context.Context, r *http.Request) (interface{}, error) {
	claims, err := extractClaims(r)
	if err != nil {
		return nil, encode.ErrAuthNotLogin.Wrap(err)
	}

	var body struct {
		PublicTenantID string `json:"publicTenantId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, encode.InvalidParams.Wrap(err)
	}
	if body.PublicTenantID == "" {
		return nil, encode.InvalidParams.Error()
	}

	return selectTenantRequest{
		Claims:         claims,
		PublicTenantID: body.PublicTenantID,
	}, nil
}

// ========== 辅助函数 ==========

func extractToken(r *http.Request) string {
	// 从 Authorization header 获取
	auth := r.Header.Get("Authorization")
	if auth != "" {
		if strings.HasPrefix(auth, "Bearer ") {
			return strings.TrimPrefix(auth, "Bearer ")
		}
		return auth
	}

	// 从 X-Token header 获取
	xToken := r.Header.Get("X-Token")
	if xToken != "" {
		return xToken
	}

	// 从 URL 参数获取
	return r.URL.Query().Get("token")
}

func extractClaims(r *http.Request) (*asdjwt.EasyOClaims, error) {
	tokenString := extractToken(r)
	if tokenString == "" {
		return nil, ErrInvalidToken
	}

	token, err := jwt.ParseWithClaims(tokenString, &asdjwt.EasyOClaims{}, asdjwt.JwtKeyFunc)
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*asdjwt.EasyOClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, ErrInvalidToken
}
