package financenotification

import (
	"context"

	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/repository/financecore"
	"github.com/icowan/cardbill/internal/services/financewechat"
	"github.com/icowan/cardbill/internal/util"
)

type TemplateConfig struct {
	ID   string
	Mode string
}

type Service interface {
	Get(ctx context.Context, accountID uint, bookID string) (*PreferencesResponse, error)
	Update(ctx context.Context, accountID uint, bookID string, req PreferencesRequest) (*PreferencesResponse, error)
	Authorize(ctx context.Context, accountID uint, req AuthorizeRequest) (*AuthorizationResponse, error)
}

type service struct {
	repository financecore.Repository
	wechat     financewechat.Service
	key        []byte
	keyVersion string
	templates  map[string]TemplateConfig
}

func NewService(repository financecore.Repository, wechat financewechat.Service, key []byte, keyVersion string, templates map[string]TemplateConfig) Service {
	copyTemplates := make(map[string]TemplateConfig, len(templates))
	for code, config := range templates {
		copyTemplates[code] = config
	}
	return &service{repository: repository, wechat: wechat, key: append([]byte(nil), key...), keyVersion: keyVersion, templates: copyTemplates}
}

func (s *service) Get(ctx context.Context, accountID uint, bookID string) (*PreferencesResponse, error) {
	if bookID == "" {
		return s.project(&financecore.NotificationPreferences{}), nil
	}
	preferences, err := s.repository.GetNotificationPreferences(ctx, accountID, bookID)
	if err != nil {
		return nil, err
	}
	return s.project(preferences), nil
}

func (s *service) Update(ctx context.Context, accountID uint, bookID string, req PreferencesRequest) (*PreferencesResponse, error) {
	if req.WeeklyReportReminder == nil && req.CardDueReminder == nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "至少提供一个提醒开关")
	}
	if req.WeeklyReportReminder != nil && *req.WeeklyReportReminder && !s.templateConfigured("weekly_report") {
		return nil, encode.NewFinanceError(encode.FinanceFeatureUnavailable, "每周提醒模板尚未配置")
	}
	if req.CardDueReminder != nil && *req.CardDueReminder && !s.templateConfigured("card_due") {
		return nil, encode.NewFinanceError(encode.FinanceFeatureUnavailable, "信用卡还款提醒模板尚未配置")
	}
	current, err := s.repository.GetNotificationPreferences(ctx, accountID, bookID)
	if err != nil {
		return nil, err
	}
	weekly, card := current.WeeklyReportReminder, current.CardDueReminder
	if req.WeeklyReportReminder != nil {
		weekly = *req.WeeklyReportReminder
	}
	if req.CardDueReminder != nil {
		card = *req.CardDueReminder
	}
	updated, err := s.repository.UpdateNotificationPreferences(ctx, accountID, bookID, weekly, card)
	if err != nil {
		return nil, err
	}
	return s.project(updated), nil
}

func (s *service) Authorize(ctx context.Context, accountID uint, req AuthorizeRequest) (*AuthorizationResponse, error) {
	if len(req.Decisions) == 0 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "订阅结果不能为空")
	}
	for templateCode := range req.Decisions {
		if !s.templateConfigured(templateCode) {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "订阅模板配置无效")
		}
	}
	if req.Code != "" {
		if s.wechat == nil || len(s.key) != 32 || s.keyVersion == "" {
			return nil, encode.NewFinanceError(encode.FinanceFeatureUnavailable, "微信身份补全暂不可用")
		}
		session, err := s.wechat.CodeToSession(ctx, req.Code)
		if err != nil {
			return nil, err
		}
		ciphertext, err := util.EncryptAESGCM(session.OpenID, s.key)
		if err != nil {
			return nil, err
		}
		if err := s.repository.UpdateWechatIdentity(ctx, accountID, session.OpenID, ciphertext, s.keyVersion); err != nil {
			return nil, err
		}
	} else {
		identity, err := s.repository.GetWechatIdentity(ctx, accountID)
		if err != nil {
			return nil, err
		}
		if identity.OpenIDCiphertext == "" {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "请重新授权微信身份")
		}
	}
	rows, err := s.repository.RecordNotificationSubscriptions(ctx, accountID, req.Decisions, s.modes())
	if err != nil {
		return nil, err
	}
	result := &AuthorizationResponse{Templates: make([]TemplateState, 0, len(rows))}
	for _, row := range rows {
		config, ok := s.templates[row.TemplateCode]
		if !ok || config.ID == "" {
			continue
		}
		result.Templates = append(result.Templates, TemplateState{TemplateID: config.ID, Mode: row.Mode, State: row.State, AvailableGrants: row.AvailableGrants, RequiresAuthorization: row.RequiresAuthorization})
	}
	return result, nil
}

func (s *service) modes() map[string]string {
	result := make(map[string]string, len(s.templates))
	for code, config := range s.templates {
		if config.ID == "" {
			continue
		}
		result[code] = config.Mode
	}
	return result
}

func (s *service) project(preferences *financecore.NotificationPreferences) *PreferencesResponse {
	result := &PreferencesResponse{
		WeeklyReportReminder: preferences.WeeklyReportReminder && s.templateConfigured("weekly_report"),
		CardDueReminder:      preferences.CardDueReminder && s.templateConfigured("card_due"),
		Templates:            make(map[string]TemplateState, len(s.templates)),
	}
	for code, config := range s.templates {
		if config.ID == "" {
			continue
		}
		result.Templates[code] = TemplateState{TemplateID: config.ID, Mode: config.Mode, State: "requires_authorization", RequiresAuthorization: true}
	}
	for _, row := range preferences.Subscriptions {
		config, ok := s.templates[row.TemplateCode]
		if !ok || config.ID == "" {
			continue
		}
		result.Templates[row.TemplateCode] = TemplateState{TemplateID: config.ID, Mode: row.Mode, State: row.State, AvailableGrants: row.AvailableGrants, RequiresAuthorization: row.RequiresAuthorization}
	}
	return result
}

func (s *service) templateConfigured(templateCode string) bool {
	config, ok := s.templates[templateCode]
	return ok && config.ID != ""
}
