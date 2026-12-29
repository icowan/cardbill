package auth

import (
	"context"
	"time"

	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"

	"github.com/icowan/cardbill/internal/repository/types"
)

type tracing struct {
	tracer opentracing.Tracer
	next   Service
}

// NewTracing 创建链路追踪装饰器
func NewTracing(tracer opentracing.Tracer) func(Service) Service {
	return func(next Service) Service {
		return &tracing{
			tracer: tracer,
			next:   next,
		}
	}
}

func (t *tracing) GetSysAccountByAccountID(ctx context.Context, accountID uint) (*types.SysAccount, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetSysAccountByAccountID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("account_id", accountID)
	return t.next.GetSysAccountByAccountID(ctx, accountID)
}

func (t *tracing) GetSysAccountByUsername(ctx context.Context, username string) (*types.SysAccount, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetSysAccountByUsername")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("username", username)
	return t.next.GetSysAccountByUsername(ctx, username)
}

func (t *tracing) CreateSysAccount(ctx context.Context, account *types.SysAccount) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.CreateSysAccount")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.CreateSysAccount(ctx, account)
}

func (t *tracing) UpdateSysAccount(ctx context.Context, account *types.SysAccount) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.UpdateSysAccount")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.UpdateSysAccount(ctx, account)
}

func (t *tracing) GetAccountByID(ctx context.Context, id uint) (*types.Account, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetAccountByID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	return t.next.GetAccountByID(ctx, id)
}

func (t *tracing) GetAccountByPhone(ctx context.Context, phone string) (*types.Account, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetAccountByPhone")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.GetAccountByPhone(ctx, phone)
}

func (t *tracing) GetAccountByAccountNo(ctx context.Context, accountNo string) (*types.Account, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetAccountByAccountNo")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("account_no", accountNo)
	return t.next.GetAccountByAccountNo(ctx, accountNo)
}

func (t *tracing) GetAccountByEmail(ctx context.Context, email string) (*types.Account, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetAccountByEmail")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.GetAccountByEmail(ctx, email)
}

// CreateAccount 创建账户
func (t *tracing) CreateAccount(ctx context.Context, account *types.Account) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.CreateAccount")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.CreateAccount(ctx, account)
}

// GetAccountByAreaCodeAndPhone 按区号+手机号查找账户
func (t *tracing) GetAccountByAreaCodeAndPhone(ctx context.Context, areaCode, phone string) (*types.Account, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetAccountByAreaCodeAndPhone")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("area_code", areaCode)
	return t.next.GetAccountByAreaCodeAndPhone(ctx, areaCode, phone)
}

// [TEMPORARY] GetOrCreateAccountByPhone 根据手机号获取或创建账户
func (t *tracing) GetOrCreateAccountByPhone(ctx context.Context, phone, nickname, avatar string) (*types.Account, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetOrCreateAccountByPhone")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.GetOrCreateAccountByPhone(ctx, phone, nickname, avatar)
}

func (t *tracing) GetAccountRoles(ctx context.Context, accountID uint) ([]types.SysRole, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetAccountRoles")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("account_id", accountID)
	return t.next.GetAccountRoles(ctx, accountID)
}

func (t *tracing) GetRoleByCode(ctx context.Context, code string) (*types.SysRole, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetRoleByCode")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("code", code)
	return t.next.GetRoleByCode(ctx, code)
}

func (t *tracing) AssignRole(ctx context.Context, accountID, roleID uint, tenantID *uint) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.AssignRole")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("account_id", accountID)
	span.SetTag("role_id", roleID)
	return t.next.AssignRole(ctx, accountID, roleID, tenantID)
}

func (t *tracing) RemoveRole(ctx context.Context, accountID, roleID uint, tenantID *uint) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.RemoveRole")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("account_id", accountID)
	span.SetTag("role_id", roleID)
	return t.next.RemoveRole(ctx, accountID, roleID, tenantID)
}

func (t *tracing) SaveSMSCode(ctx context.Context, code *types.SysSmsCode) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.SaveSMSCode")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.SaveSMSCode(ctx, code)
}

func (t *tracing) GetValidSMSCode(ctx context.Context, phone, purpose string) (*types.SysSmsCode, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetValidSMSCode")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.GetValidSMSCode(ctx, phone, purpose)
}

func (t *tracing) MarkSMSCodeVerified(ctx context.Context, id uint) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.MarkSMSCodeVerified")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("id", id)
	return t.next.MarkSMSCodeVerified(ctx, id)
}

func (t *tracing) CleanExpiredSMSCodes(ctx context.Context) error {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.CleanExpiredSMSCodes")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.CleanExpiredSMSCodes(ctx)
}

func (t *tracing) GetRecentSMSCode(ctx context.Context, phone, purpose string, within time.Duration) (*types.SysSmsCode, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetRecentSMSCode")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	return t.next.GetRecentSMSCode(ctx, phone, purpose, within)
}

func (t *tracing) GetAccountTenants(ctx context.Context, accountID uint) ([]types.Tenant, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetAccountTenants")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("account_id", accountID)
	return t.next.GetAccountTenants(ctx, accountID)
}

func (t *tracing) GetTenantByPublicID(ctx context.Context, publicTenantID string) (*types.Tenant, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.GetTenantByPublicID")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("public_tenant_id", publicTenantID)
	return t.next.GetTenantByPublicID(ctx, publicTenantID)
}

func (t *tracing) IsAccountInTenant(ctx context.Context, accountID uint, tenantID uint) (bool, error) {
	span, ctx := opentracing.StartSpanFromContextWithTracer(ctx, t.tracer, "repository.auth.IsAccountInTenant")
	defer span.Finish()
	ext.DBType.Set(span, "mysql")
	span.SetTag("account_id", accountID)
	span.SetTag("tenant_id", tenantID)
	return t.next.IsAccountInTenant(ctx, accountID, tenantID)
}
