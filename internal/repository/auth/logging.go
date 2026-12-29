package auth

import (
	"context"
	"time"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"

	"github.com/icowan/cardbill/internal/repository/types"
)

type logging struct {
	logger     log.Logger
	traceIdKey string
	next       Service
}

// NewLogging 创建日志装饰器
func NewLogging(logger log.Logger, traceIdKey string) func(Service) Service {
	return func(next Service) Service {
		return &logging{
			logger:     log.With(logger, "repository", "auth"),
			traceIdKey: traceIdKey,
			next:       next,
		}
	}
}

func (l *logging) GetSysAccountByAccountID(ctx context.Context, accountID uint) (account *types.SysAccount, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetSysAccountByAccountID",
			"accountID", accountID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetSysAccountByAccountID(ctx, accountID)
}

func (l *logging) GetSysAccountByUsername(ctx context.Context, username string) (account *types.SysAccount, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetSysAccountByUsername",
			"username", username,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetSysAccountByUsername(ctx, username)
}

func (l *logging) CreateSysAccount(ctx context.Context, account *types.SysAccount) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CreateSysAccount",
			"accountID", account.AccountID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CreateSysAccount(ctx, account)
}

func (l *logging) UpdateSysAccount(ctx context.Context, account *types.SysAccount) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "UpdateSysAccount",
			"id", account.ID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.UpdateSysAccount(ctx, account)
}

func (l *logging) GetAccountByID(ctx context.Context, id uint) (account *types.Account, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetAccountByID",
			"id", id,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetAccountByID(ctx, id)
}

func (l *logging) GetAccountByPhone(ctx context.Context, phone string) (account *types.Account, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetAccountByPhone",
			"phone", phone,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetAccountByPhone(ctx, phone)
}

func (l *logging) GetAccountByAccountNo(ctx context.Context, accountNo string) (account *types.Account, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetAccountByAccountNo",
			"accountNo", accountNo,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetAccountByAccountNo(ctx, accountNo)
}

func (l *logging) GetAccountByEmail(ctx context.Context, email string) (account *types.Account, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetAccountByEmail",
			"email", email,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetAccountByEmail(ctx, email)
}

// CreateAccount 创建账户
func (l *logging) CreateAccount(ctx context.Context, account *types.Account) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CreateAccount",
			"phone", account.Phone,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CreateAccount(ctx, account)
}

// GetAccountByAreaCodeAndPhone 按区号+手机号查找账户
func (l *logging) GetAccountByAreaCodeAndPhone(ctx context.Context, areaCode, phone string) (account *types.Account, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetAccountByAreaCodeAndPhone",
			"areaCode", areaCode,
			"phone", phone,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetAccountByAreaCodeAndPhone(ctx, areaCode, phone)
}

// [TEMPORARY] GetOrCreateAccountByPhone 根据手机号获取或创建账户
func (l *logging) GetOrCreateAccountByPhone(ctx context.Context, phone, nickname, avatar string) (account *types.Account, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetOrCreateAccountByPhone",
			"phone", phone,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetOrCreateAccountByPhone(ctx, phone, nickname, avatar)
}

func (l *logging) GetAccountRoles(ctx context.Context, accountID uint) (roles []types.SysRole, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetAccountRoles",
			"accountID", accountID,
			"rolesCount", len(roles),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetAccountRoles(ctx, accountID)
}

func (l *logging) GetRoleByCode(ctx context.Context, code string) (role *types.SysRole, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetRoleByCode",
			"code", code,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetRoleByCode(ctx, code)
}

func (l *logging) AssignRole(ctx context.Context, accountID, roleID uint, tenantID *uint) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "AssignRole",
			"accountID", accountID,
			"roleID", roleID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.AssignRole(ctx, accountID, roleID, tenantID)
}

func (l *logging) RemoveRole(ctx context.Context, accountID, roleID uint, tenantID *uint) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "RemoveRole",
			"accountID", accountID,
			"roleID", roleID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.RemoveRole(ctx, accountID, roleID, tenantID)
}

func (l *logging) SaveSMSCode(ctx context.Context, code *types.SysSmsCode) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "SaveSMSCode",
			"phone", code.Phone,
			"purpose", code.Purpose,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.SaveSMSCode(ctx, code)
}

func (l *logging) GetValidSMSCode(ctx context.Context, phone, purpose string) (code *types.SysSmsCode, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetValidSMSCode",
			"phone", phone,
			"purpose", purpose,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetValidSMSCode(ctx, phone, purpose)
}

func (l *logging) MarkSMSCodeVerified(ctx context.Context, id uint) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "MarkSMSCodeVerified",
			"id", id,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.MarkSMSCodeVerified(ctx, id)
}

func (l *logging) CleanExpiredSMSCodes(ctx context.Context) (err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "CleanExpiredSMSCodes",
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.CleanExpiredSMSCodes(ctx)
}

func (l *logging) GetRecentSMSCode(ctx context.Context, phone, purpose string, within time.Duration) (code *types.SysSmsCode, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetRecentSMSCode",
			"phone", phone,
			"purpose", purpose,
			"within", within,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetRecentSMSCode(ctx, phone, purpose, within)
}

func (l *logging) GetAccountTenants(ctx context.Context, accountID uint) (tenants []types.Tenant, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetAccountTenants",
			"accountID", accountID,
			"tenantsCount", len(tenants),
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetAccountTenants(ctx, accountID)
}

func (l *logging) GetTenantByPublicID(ctx context.Context, publicTenantID string) (tenant *types.Tenant, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "GetTenantByPublicID",
			"publicTenantID", publicTenantID,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.GetTenantByPublicID(ctx, publicTenantID)
}

func (l *logging) IsAccountInTenant(ctx context.Context, accountID uint, tenantID uint) (isIn bool, err error) {
	defer func(begin time.Time) {
		_ = level.Debug(l.logger).Log(
			l.traceIdKey, ctx.Value(l.traceIdKey),
			"method", "IsAccountInTenant",
			"accountID", accountID,
			"tenantID", tenantID,
			"isIn", isIn,
			"took", time.Since(begin),
			"err", err,
		)
	}(time.Now())
	return l.next.IsAccountInTenant(ctx, accountID, tenantID)
}
