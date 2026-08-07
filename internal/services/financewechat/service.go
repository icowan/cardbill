package financewechat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/go-kit/kit/endpoint"
	httptransport "github.com/go-kit/kit/transport/http"
	"github.com/icowan/cardbill/internal/encode"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type Session struct {
	OpenID  string
	UnionID string
}

type TemplateValue struct {
	Value string `json:"value"`
}

type SendRequest struct {
	OpenID           string
	TemplateID       string
	Page             string
	MiniProgramState string
	Data             map[string]TemplateValue
}

type APIError struct {
	Code       int
	Message    string
	HTTPStatus int
	Retryable  bool
}

func (e *APIError) Error() string {
	return fmt.Sprintf("wechat api error code=%d message=%s", e.Code, e.Message)
}

type Service interface {
	CodeToSession(ctx context.Context, code string) (Session, error)
	SendSubscribeMessage(ctx context.Context, request SendRequest) error
}

type service struct {
	client       endpoint.Endpoint
	accessClient endpoint.Endpoint
	sendClient   endpoint.Endpoint
	accessMu     sync.Mutex
	cachedToken  string
	accessExpiry time.Time
}

func New(baseURL, appID, secret string, timeout time.Duration) (Service, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: timeout, Transport: otelhttp.NewTransport(http.DefaultTransport)}
	return &service{
		client:       httptransport.NewClient(http.MethodGet, u, (&sessionEncoder{appID: appID, secret: secret}).Encode, decodeSessionResponse, httptransport.SetClient(client)).Endpoint(),
		accessClient: httptransport.NewClient(http.MethodGet, u, (&accessTokenEncoder{appID: appID, secret: secret}).Encode, decodeAccessTokenResponse, httptransport.SetClient(client)).Endpoint(),
		sendClient:   httptransport.NewClient(http.MethodPost, u, encodeSendRequest, decodeSendResponse, httptransport.SetClient(client)).Endpoint(),
	}, nil
}

type sessionRequest struct{ Code string }
type sessionResponse struct {
	OpenID  string `json:"openid"`
	UnionID string `json:"unionid"`
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}
type sessionEncoder struct{ appID, secret string }

func (e *sessionEncoder) Encode(_ context.Context, request *http.Request, value interface{}) error {
	req := value.(sessionRequest)
	request.URL.Path = "/sns/jscode2session"
	query := request.URL.Query()
	query.Set("appid", e.appID)
	query.Set("secret", e.secret)
	query.Set("js_code", req.Code)
	query.Set("grant_type", "authorization_code")
	request.URL.RawQuery = query.Encode()
	return nil
}

func decodeSessionResponse(_ context.Context, response *http.Response) (interface{}, error) {
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, &APIError{HTTPStatus: response.StatusCode, Message: fmt.Sprintf("wechat http status %d", response.StatusCode), Retryable: response.StatusCode >= 500 || response.StatusCode == http.StatusTooManyRequests}
	}
	var result sessionResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return nil, err
	}
	if result.ErrCode != 0 {
		return nil, encode.NewFinanceError(encode.FinanceUnauthorized, "微信登录凭证无效")
	}
	if result.OpenID == "" {
		return nil, fmt.Errorf("wechat response missing openid")
	}
	return result, nil
}

func (s *service) CodeToSession(ctx context.Context, code string) (Session, error) {
	value, err := s.client(ctx, sessionRequest{Code: code})
	if err != nil {
		return Session{}, err
	}
	result := value.(sessionResponse)
	return Session{OpenID: result.OpenID, UnionID: result.UnionID}, nil
}

type accessTokenRequest struct{}
type accessTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}
type accessTokenEncoder struct{ appID, secret string }

func (e *accessTokenEncoder) Encode(_ context.Context, request *http.Request, _ interface{}) error {
	request.URL.Path = "/cgi-bin/token"
	query := request.URL.Query()
	query.Set("grant_type", "client_credential")
	query.Set("appid", e.appID)
	query.Set("secret", e.secret)
	request.URL.RawQuery = query.Encode()
	return nil
}

func decodeAccessTokenResponse(_ context.Context, response *http.Response) (interface{}, error) {
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, &APIError{HTTPStatus: response.StatusCode, Message: fmt.Sprintf("wechat http status %d", response.StatusCode), Retryable: response.StatusCode >= 500 || response.StatusCode == http.StatusTooManyRequests}
	}
	var result accessTokenResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return nil, err
	}
	if result.ErrCode != 0 || result.AccessToken == "" {
		return nil, &APIError{Code: result.ErrCode, Message: result.ErrMsg}
	}
	return result, nil
}

func (s *service) accessToken(ctx context.Context) (string, error) {
	s.accessMu.Lock()
	defer s.accessMu.Unlock()
	if s.cachedToken != "" && time.Now().Before(s.accessExpiry) {
		return s.cachedToken, nil
	}
	value, err := s.accessClient(ctx, accessTokenRequest{})
	if err != nil {
		return "", err
	}
	result := value.(accessTokenResponse)
	s.cachedToken = result.AccessToken
	validFor := time.Duration(result.ExpiresIn) * time.Second
	if validFor <= time.Minute {
		validFor = time.Second
	}
	s.accessExpiry = time.Now().Add(validFor - time.Minute)
	return s.cachedToken, nil
}

type sendResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

func encodeSendRequest(ctx context.Context, request *http.Request, value interface{}) error {
	request.URL.Path = "/cgi-bin/message/subscribe/send"
	payload := value.(sendRequest)
	request.URL.RawQuery = "access_token=" + url.QueryEscape(payload.AccessToken)
	request.Header.Set("Content-Type", "application/json")
	return httptransport.EncodeJSONRequest(ctx, request, payload)
}

type sendRequest struct {
	AccessToken      string                   `json:"-"`
	Touser           string                   `json:"touser"`
	TemplateID       string                   `json:"template_id"`
	Page             string                   `json:"page,omitempty"`
	MiniProgramState string                   `json:"miniprogram_state,omitempty"`
	Data             map[string]TemplateValue `json:"data"`
}

func decodeSendResponse(_ context.Context, response *http.Response) (interface{}, error) {
	defer response.Body.Close()
	var result sendResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK || result.ErrCode != 0 {
		return nil, &APIError{Code: result.ErrCode, Message: result.ErrMsg, HTTPStatus: response.StatusCode, Retryable: response.StatusCode >= 500 || response.StatusCode == http.StatusTooManyRequests}
	}
	return result, nil
}

func (s *service) SendSubscribeMessage(ctx context.Context, request SendRequest) error {
	if request.OpenID == "" || request.TemplateID == "" {
		return &APIError{Message: "wechat send request missing identity or template"}
	}
	token, err := s.accessToken(ctx)
	if err != nil {
		return err
	}
	send := func(accessToken string) error {
		_, sendErr := s.sendClient(ctx, sendRequest{AccessToken: accessToken, Touser: request.OpenID, TemplateID: request.TemplateID, Page: request.Page, MiniProgramState: request.MiniProgramState, Data: request.Data})
		return sendErr
	}
	err = send(token)
	if apiErr, ok := err.(*APIError); ok && apiErr.Code == 40001 {
		s.accessMu.Lock()
		s.cachedToken = ""
		s.accessExpiry = time.Time{}
		s.accessMu.Unlock()
		token, refreshErr := s.accessToken(ctx)
		if refreshErr != nil {
			return refreshErr
		}
		err = send(token)
	}
	return err
}
