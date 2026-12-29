package financeexport

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"time"

	"github.com/icowan/cardbill/internal/encode"
	repexport "github.com/icowan/cardbill/internal/repository/financeexport"
	"github.com/icowan/cardbill/internal/repository/types"
	"github.com/icowan/cardbill/internal/util"
)

type Service interface {
	Create(ctx context.Context, accountID uint, req CreateRequest) (*CreateResponse, error)
	Get(ctx context.Context, accountID uint, exportID string) (*StatusResponse, error)
	GenerateDownloadToken(ctx context.Context, accountID uint, exportID string) (*DownloadTokenResponse, error)
	Download(ctx context.Context, accountID uint, exportID, token string) (*DownloadArchive, error)
}

type service struct {
	repository repexport.Repository
	enqueuer   Enqueuer
	storage    ArchiveStorage
}

func NewService(repository repexport.Repository, options ...CreationOption) Service {
	s := &service{repository: repository}
	for _, option := range options {
		option(s)
	}
	return s
}

func New(repository repexport.Repository, options ...CreationOption) Service {
	return NewService(repository, options...)
}

func (s *service) Create(ctx context.Context, accountID uint, req CreateRequest) (*CreateResponse, error) {
	if req.Scope != ScopeProfile && req.Scope != ScopeBook {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "导出范围无效")
	}
	task, err := s.repository.Create(ctx, accountID, repexport.CreateInput{Scope: req.Scope, BookID: req.BookID}, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	processCtx := util.DetachContext(ctx)
	if s.enqueuer == nil {
		return nil, s.markStartFailed(processCtx, task.PublicID)
	}
	if err := s.enqueuer.Enqueue(processCtx, task.PublicID); err != nil {
		return nil, s.markStartFailed(processCtx, task.PublicID)
	}
	return &CreateResponse{ExportID: task.PublicID, Status: task.Status, ExpiresAt: task.ExpiresAt.UTC().Format(time.RFC3339)}, nil
}

func (s *service) markStartFailed(ctx context.Context, exportID string) error {
	_ = s.repository.MarkFailed(ctx, exportID, "导出任务启动失败", time.Now().UTC())
	return encode.NewFinanceError(encode.FinanceInternal, "导出任务启动失败")
}

func (s *service) GenerateDownloadToken(ctx context.Context, accountID uint, exportID string) (*DownloadTokenResponse, error) {
	token, err := s.repository.GenerateDownloadToken(ctx, accountID, exportID, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	return &DownloadTokenResponse{Token: token}, nil
}

func (s *service) Get(ctx context.Context, accountID uint, exportID string) (*StatusResponse, error) {
	task, err := s.repository.Get(ctx, accountID, exportID, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	return projectStatus(task), nil
}

func (s *service) Download(ctx context.Context, accountID uint, exportID, token string) (*DownloadArchive, error) {
	if token == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "下载令牌不能为空")
	}
	if s.storage == nil {
		return nil, encode.NewFinanceError(encode.FinanceFeatureUnavailable, "导出归档暂不可用")
	}
	now := time.Now().UTC()
	task, err := s.repository.Get(ctx, accountID, exportID, now)
	if err != nil {
		return nil, err
	}
	if task.Status == StatusExpired || !task.ExpiresAt.After(now) {
		return nil, encode.NewFinanceError(encode.FinanceConflict, "导出已过期")
	}
	if task.Status != StatusReady || task.ObjectKey == "" {
		return nil, encode.NewFinanceError(encode.FinanceConflict, "导出尚未就绪")
	}
	if task.DownloadTokenConsumedAt != nil {
		return nil, encode.NewFinanceError(encode.FinanceConflict, "下载令牌已使用")
	}
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])
	if subtle.ConstantTimeCompare([]byte(task.DownloadTokenHash), []byte(tokenHash)) != 1 {
		return nil, encode.NewFinanceError(encode.FinanceForbidden, "下载令牌无效")
	}
	archive, err := s.storage.Open(ctx, task.ObjectKey)
	if err != nil {
		return nil, encode.NewFinanceError(encode.FinanceNotFound, "导出归档不可用")
	}
	consumed, err := s.repository.ConsumeDownloadToken(ctx, accountID, exportID, tokenHash, now)
	if err != nil {
		_ = archive.Close()
		return nil, err
	}
	return &DownloadArchive{Reader: archive, FileName: "mingzhang-" + consumed.PublicID + ".zip"}, nil
}

func projectStatus(task *types.FinanceExportTask) *StatusResponse {
	response := &StatusResponse{ExportID: task.PublicID, Scope: task.Scope, Status: task.Status, ExpiresAt: task.ExpiresAt.UTC().Format(time.RFC3339), FailureMessage: task.FailureMessage}
	if task.ReadyAt != nil {
		response.ReadyAt = task.ReadyAt.UTC().Format(time.RFC3339)
	}
	return response
}
