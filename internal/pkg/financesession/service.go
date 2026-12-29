package financesession

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
	"github.com/icowan/cardbill/internal/mingzhang/model"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/icowan/cardbill/internal/services/financewechat"
	"github.com/icowan/cardbill/internal/util"
)

type Service interface {
	Login(ctx context.Context, req LoginRequest) (*SessionResponse, error)
	Refresh(ctx context.Context, req RefreshRequest) (*SessionResponse, error)
	Logout(ctx context.Context, accountID uint, req LogoutRequest) error
	Get(ctx context.Context, accountID uint) (*SessionResponse, error)
	UpdateProfile(ctx context.Context, accountID uint, req ProfileRequest) (*SessionResponse, error)
	UpdatePrivacyConsent(ctx context.Context, accountID uint, req PrivacyConsent) (*SessionResponse, error)
}
type service struct {
	repository       financecore.Repository
	wechat           financewechat.Service
	tokens           *financeauth.Manager
	refreshTTL       time.Duration
	devLogin         bool
	policyVersion    string
	openidKey        []byte
	openidKeyVersion string
}

type Option func(*service)

func WithPrivacyConfig(policyVersion string, openidKey []byte, keyVersion string) Option {
	return func(s *service) {
		s.policyVersion = policyVersion
		s.openidKey = append([]byte(nil), openidKey...)
		s.openidKeyVersion = keyVersion
	}
}

func NewService(repository financecore.Repository, wechat financewechat.Service, tokens *financeauth.Manager, refreshTTL time.Duration, devLogin bool, options ...Option) Service {
	s := &service{repository: repository, wechat: wechat, tokens: tokens, refreshTTL: refreshTTL, devLogin: devLogin, policyVersion: "2026-08-04"}
	for _, option := range options {
		option(s)
	}
	return s
}
func (s *service) Login(ctx context.Context, req LoginRequest) (*SessionResponse, error) {
	if req.Code == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "微信登录 code 不能为空")
	}
	display := req.DisplayName
	if display == "" {
		display = "明账用户"
	}
	var user *model.FinanceUser
	if s.devLogin {
		var err error
		user, err = s.repository.FindOrCreateDevUser(ctx, "dev:"+req.Code, display)
		if err != nil {
			return nil, err
		}
	} else {
		if !req.PrivacyConsent.Accepted || req.PrivacyConsent.PolicyVersion != s.policyVersion {
			return nil, encode.NewFinanceError(encode.FinancePrivacyRequired, "请先同意当前隐私政策")
		}
		session, err := s.wechat.CodeToSession(ctx, req.Code)
		if err != nil {
			return nil, err
		}
		ciphertext, err := util.EncryptAESGCM(session.OpenID, s.openidKey)
		if err != nil {
			return nil, err
		}
		consentedAt := time.Now().UTC()
		user, err = s.repository.FindOrCreateWechatUser(ctx, session.OpenID, display, s.policyVersion, ciphertext, s.openidKeyVersion, &consentedAt)
		if err != nil {
			return nil, err
		}
	}
	return s.issue(ctx, user)
}
func (s *service) issue(ctx context.Context, user *model.FinanceUser) (*SessionResponse, error) {
	access, err := s.tokens.AccessToken(user.ID)
	if err != nil {
		return nil, err
	}
	plain, hash, err := financeauth.NewRefreshToken()
	if err != nil {
		return nil, err
	}
	family, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	token := &model.FinanceRefreshToken{UserID: user.ID, FamilyID: family.String(), Generation: 1, TokenHash: hash, Status: "active", ExpiresAt: time.Now().UTC().Add(s.refreshTTL), CreatedAt: time.Now().UTC()}
	if err := s.repository.CreateRefreshToken(ctx, token); err != nil {
		return nil, err
	}
	response, err := s.response(ctx, user, true)
	if err != nil {
		return nil, err
	}
	response.AccessToken = access
	response.RefreshToken = plain
	response.RefreshFamilyID = token.FamilyID
	return response, nil
}
func (s *service) Refresh(ctx context.Context, req RefreshRequest) (*SessionResponse, error) {
	if req.RefreshToken == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "刷新令牌不能为空")
	}
	plain, nextHash, err := financeauth.NewRefreshToken()
	if err != nil {
		return nil, err
	}
	next, err := s.repository.RotateRefreshToken(ctx, financeauth.HashToken(req.RefreshToken), nextHash, time.Now().UTC().Add(s.refreshTTL))
	if err != nil {
		return nil, err
	}
	user, err := s.repository.GetUser(ctx, next.UserID)
	if err != nil {
		return nil, err
	}
	access, err := s.tokens.AccessToken(user.ID)
	if err != nil {
		return nil, err
	}
	response, err := s.response(ctx, user, true)
	if err != nil {
		return nil, err
	}
	response.AccessToken = access
	response.RefreshToken = plain
	response.RefreshFamilyID = next.FamilyID
	return response, nil
}
func (s *service) Logout(ctx context.Context, accountID uint, req LogoutRequest) error {
	if req.FamilyID == "" {
		return encode.NewFinanceError(encode.FinanceValidation, "令牌族不能为空")
	}
	return s.repository.RevokeTokenFamily(ctx, req.FamilyID)
}
func (s *service) Get(ctx context.Context, accountID uint) (*SessionResponse, error) {
	user, err := s.repository.GetUser(ctx, accountID)
	if err != nil {
		return nil, err
	}
	return s.response(ctx, user, false)
}
func (s *service) UpdateProfile(ctx context.Context, accountID uint, req ProfileRequest) (*SessionResponse, error) {
	user, err := s.repository.UpdateUser(ctx, accountID, req.DisplayName)
	if err != nil {
		return nil, err
	}
	return s.response(ctx, user, false)
}

func (s *service) UpdatePrivacyConsent(ctx context.Context, accountID uint, req PrivacyConsent) (*SessionResponse, error) {
	if !req.Accepted || req.PolicyVersion != s.policyVersion {
		return nil, encode.NewFinanceError(encode.FinancePrivacyRequired, "隐私政策版本无效")
	}
	if _, err := s.repository.UpdatePrivacyConsent(ctx, accountID, s.policyVersion, time.Now().UTC()); err != nil {
		return nil, err
	}
	user, err := s.repository.GetUser(ctx, accountID)
	if err != nil {
		return nil, err
	}
	return s.response(ctx, user, false)
}

func (s *service) response(ctx context.Context, user *model.FinanceUser, _ bool) (*SessionResponse, error) {
	profile, err := s.repository.GetUserProfile(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	privacyRequired := false
	if !s.devLogin {
		privacyRequired = profile == nil || profile.PrivacyConsentedAt == nil || profile.PrivacyPolicyVersion != s.policyVersion
	}
	return &SessionResponse{AccountID: user.PublicID, DisplayName: user.DisplayName, Status: user.Status, PrivacyConsentRequired: privacyRequired, PrivacyPolicyVersion: s.policyVersion}, nil
}
