package auth

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"github.com/icowan/cardbill/internal/encode"
	asdjwt "github.com/icowan/cardbill/internal/jwt"
)

// Endpoints auth 端点集合
type Endpoints struct {
	LoginByPasswordEndpoint endpoint.Endpoint
	LoginByPhoneEndpoint    endpoint.Endpoint
	LoginByLDAPEndpoint     endpoint.Endpoint
	SendSMSCodeEndpoint     endpoint.Endpoint
	LogoutEndpoint          endpoint.Endpoint
	RefreshTokenEndpoint    endpoint.Endpoint
	GetCurrentUserEndpoint  endpoint.Endpoint
	SelectEntryModeEndpoint endpoint.Endpoint
	SelectTenantEndpoint    endpoint.Endpoint
}

// NewEndpoint 创建端点
func NewEndpoint(s Service, dmw map[string][]endpoint.Middleware) Endpoints {
	eps := Endpoints{
		LoginByPasswordEndpoint: makeLoginByPasswordEndpoint(s),
		LoginByPhoneEndpoint:    makeLoginByPhoneEndpoint(s),
		LoginByLDAPEndpoint:     makeLoginByLDAPEndpoint(s),
		SendSMSCodeEndpoint:     makeSendSMSCodeEndpoint(s),
		LogoutEndpoint:          makeLogoutEndpoint(s),
		RefreshTokenEndpoint:    makeRefreshTokenEndpoint(s),
		GetCurrentUserEndpoint:  makeGetCurrentUserEndpoint(s),
		SelectEntryModeEndpoint: makeSelectEntryModeEndpoint(s),
		SelectTenantEndpoint:    makeSelectTenantEndpoint(s),
	}

	// 应用中间件
	for _, m := range dmw["Auth"] {
		eps.LoginByPasswordEndpoint = m(eps.LoginByPasswordEndpoint)
		eps.LoginByPhoneEndpoint = m(eps.LoginByPhoneEndpoint)
		eps.LoginByLDAPEndpoint = m(eps.LoginByLDAPEndpoint)
		eps.SendSMSCodeEndpoint = m(eps.SendSMSCodeEndpoint)
		eps.LogoutEndpoint = m(eps.LogoutEndpoint)
		eps.RefreshTokenEndpoint = m(eps.RefreshTokenEndpoint)
		eps.GetCurrentUserEndpoint = m(eps.GetCurrentUserEndpoint)
		eps.SelectEntryModeEndpoint = m(eps.SelectEntryModeEndpoint)
		eps.SelectTenantEndpoint = m(eps.SelectTenantEndpoint)
	}

	return eps
}

// ========== 端点请求/响应类型 ==========

type loginByPasswordRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	TenantID *uint  `json:"tenantId,omitempty"`
}

type loginByPhoneRequest struct {
	Phone    string `json:"phone"`
	Code     string `json:"code"`
	TenantID *uint  `json:"tenantId,omitempty"`
}

type loginByLDAPRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	TenantID *uint  `json:"tenantId,omitempty"`
}

type sendSMSCodeRequest struct {
	Phone   string `json:"phone"`
	Purpose string `json:"purpose,omitempty"`
}

type logoutRequest struct {
	Token  string
	Claims *asdjwt.EasyOClaims
}

type refreshTokenRequest struct {
	Claims *asdjwt.EasyOClaims
}

type getCurrentUserRequest struct {
	Claims *asdjwt.EasyOClaims
}

type selectEntryModeRequest struct {
	Claims         *asdjwt.EasyOClaims
	Mode           string `json:"mode"`
	PublicTenantID string `json:"publicTenantId,omitempty"`
}

type selectTenantRequest struct {
	Claims         *asdjwt.EasyOClaims
	PublicTenantID string `json:"publicTenantId"`
}

// ========== 端点实现 ==========

func makeLoginByPasswordEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(loginByPasswordRequest)
		resp, err := s.LoginByPassword(ctx, LoginByPasswordRequest{
			Username: req.Username,
			Password: req.Password,
			TenantID: req.TenantID,
		})
		return encode.Response{Data: resp, Error: err}, nil
	}
}

func makeLoginByPhoneEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(loginByPhoneRequest)
		resp, err := s.LoginByPhone(ctx, LoginByPhoneRequest{
			Phone:    req.Phone,
			Code:     req.Code,
			TenantID: req.TenantID,
		})
		return encode.Response{Data: resp, Error: err}, nil
	}
}

func makeLoginByLDAPEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(loginByLDAPRequest)
		resp, err := s.LoginByLDAP(ctx, LoginByLDAPRequest{
			Username: req.Username,
			Password: req.Password,
			TenantID: req.TenantID,
		})
		return encode.Response{Data: resp, Error: err}, nil
	}
}

func makeSendSMSCodeEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(sendSMSCodeRequest)
		resp, err := s.SendSMSCode(ctx, SendSMSCodeRequest{
			Phone:   req.Phone,
			Purpose: req.Purpose,
		})
		return encode.Response{Data: resp, Error: err}, nil
	}
}

func makeLogoutEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(logoutRequest)
		var accountID uint
		if req.Claims != nil {
			accountID = req.Claims.AccountID
		}
		err := s.Logout(ctx, req.Token, accountID)
		return encode.Response{Data: map[string]bool{"success": err == nil}, Error: err}, nil
	}
}

func makeRefreshTokenEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(refreshTokenRequest)
		resp, err := s.RefreshToken(ctx, req.Claims)
		return encode.Response{Data: resp, Error: err}, nil
	}
}

func makeGetCurrentUserEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(getCurrentUserRequest)
		resp, err := s.GetCurrentUser(ctx, req.Claims)
		return encode.Response{Data: resp, Error: err}, nil
	}
}

func makeSelectEntryModeEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(selectEntryModeRequest)
		resp, err := s.SelectEntryMode(ctx, req.Claims, SelectEntryModeRequest{
			Mode:           req.Mode,
			PublicTenantID: req.PublicTenantID,
		})
		return encode.Response{Data: resp, Error: err}, nil
	}
}

func makeSelectTenantEndpoint(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(selectTenantRequest)
		resp, err := s.SelectTenant(ctx, req.Claims, SelectTenantRequest{
			PublicTenantID: req.PublicTenantID,
		})
		return encode.Response{Data: resp, Error: err}, nil
	}
}
