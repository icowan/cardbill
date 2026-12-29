package auth

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/icowan/cardbill/internal/repository/types"
)

// generateUUID generates a new UUID string
func generateUUID() string {
	return uuid.New().String()
}

// Service auth 仓储服务接口
type Service interface {
	// SysAccount 系统账户相关
	GetSysAccountByAccountID(ctx context.Context, accountID uint) (*types.SysAccount, error)
	GetSysAccountByUsername(ctx context.Context, username string) (*types.SysAccount, error)
	CreateSysAccount(ctx context.Context, account *types.SysAccount) error
	UpdateSysAccount(ctx context.Context, account *types.SysAccount) error

	// Account 账户相关（现有 accounts 表）
	GetAccountByID(ctx context.Context, id uint) (*types.Account, error)
	GetAccountByPhone(ctx context.Context, phone string) (*types.Account, error)
	GetAccountByAccountNo(ctx context.Context, accountNo string) (*types.Account, error)
	GetAccountByEmail(ctx context.Context, email string) (*types.Account, error)
	// CreateAccount 创建账户
	CreateAccount(ctx context.Context, account *types.Account) error
	// GetAccountByAreaCodeAndPhone 按区号+手机号查找账户
	GetAccountByAreaCodeAndPhone(ctx context.Context, areaCode, phone string) (*types.Account, error)
	// [TEMPORARY] GetOrCreateAccountByPhone 根据手机号获取或创建账户
	GetOrCreateAccountByPhone(ctx context.Context, phone, nickname, avatar string) (*types.Account, error)

	// Role 角色相关
	GetAccountRoles(ctx context.Context, accountID uint) ([]types.SysRole, error)
	GetRoleByCode(ctx context.Context, code string) (*types.SysRole, error)
	AssignRole(ctx context.Context, accountID, roleID uint, tenantID *uint) error
	RemoveRole(ctx context.Context, accountID, roleID uint, tenantID *uint) error

	// Tenant 租户相关
	GetAccountTenants(ctx context.Context, accountID uint) ([]types.Tenant, error)
	GetTenantByPublicID(ctx context.Context, publicTenantID string) (*types.Tenant, error)
	IsAccountInTenant(ctx context.Context, accountID uint, tenantID uint) (bool, error)

	// SMS Code 短信验证码相关
	SaveSMSCode(ctx context.Context, code *types.SysSmsCode) error
	GetValidSMSCode(ctx context.Context, phone, purpose string) (*types.SysSmsCode, error)
	MarkSMSCodeVerified(ctx context.Context, id uint) error
	CleanExpiredSMSCodes(ctx context.Context) error

	// 最近发送检查
	GetRecentSMSCode(ctx context.Context, phone, purpose string, within time.Duration) (*types.SysSmsCode, error)
}

type service struct {
	db *gorm.DB
}

// New 创建 auth 仓储服务
func New(db *gorm.DB) Service {
	return &service{db: db}
}

// ========== SysAccount ==========

func (s *service) GetSysAccountByAccountID(ctx context.Context, accountID uint) (*types.SysAccount, error) {
	var account types.SysAccount
	err := s.db.WithContext(ctx).
		Preload("Account").
		Where("account_id = ?", accountID).
		First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (s *service) GetSysAccountByUsername(ctx context.Context, username string) (*types.SysAccount, error) {
	var account types.SysAccount
	err := s.db.WithContext(ctx).
		Preload("Account").
		Where("username = ?", username).
		First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (s *service) CreateSysAccount(ctx context.Context, account *types.SysAccount) error {
	return s.db.WithContext(ctx).Create(account).Error
}

func (s *service) UpdateSysAccount(ctx context.Context, account *types.SysAccount) error {
	return s.db.WithContext(ctx).Save(account).Error
}

// ========== Account ==========

func (s *service) GetAccountByID(ctx context.Context, id uint) (*types.Account, error) {
	var account types.Account
	err := s.db.WithContext(ctx).
		Where("id = ?", id).
		First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (s *service) GetAccountByPhone(ctx context.Context, phone string) (*types.Account, error) {
	var account types.Account
	err := s.db.WithContext(ctx).
		Where("phone = ? AND deleted_at IS NULL", phone).
		First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (s *service) GetAccountByAccountNo(ctx context.Context, accountNo string) (*types.Account, error) {
	var account types.Account
	err := s.db.WithContext(ctx).
		Where("account_no = ? AND deleted_at IS NULL", accountNo).
		First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (s *service) GetAccountByEmail(ctx context.Context, email string) (*types.Account, error) {
	var account types.Account
	err := s.db.WithContext(ctx).
		Where("email = ? AND deleted_at IS NULL", email).
		First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

// CreateAccount 创建账户
func (s *service) CreateAccount(ctx context.Context, account *types.Account) error {
	return s.db.WithContext(ctx).Create(account).Error
}

// GetAccountByAreaCodeAndPhone 按区号+手机号查找账户
func (s *service) GetAccountByAreaCodeAndPhone(ctx context.Context, areaCode, phone string) (*types.Account, error) {
	var account types.Account
	err := s.db.WithContext(ctx).
		Where("area_code = ? AND phone = ? AND deleted_at IS NULL", areaCode, phone).
		First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

// [TEMPORARY] GetOrCreateAccountByPhone 根据手机号获取或创建账户
func (s *service) GetOrCreateAccountByPhone(ctx context.Context, phone, nickname, avatar string) (*types.Account, error) {
	var account types.Account
	err := s.db.WithContext(ctx).
		Where("phone = ? AND deleted_at IS NULL", phone).
		First(&account).Error

	if err == nil {
		// 账户已存在，更新昵称和头像（如果有新值）
		needUpdate := false
		if nickname != "" && account.Name == "" {
			account.Name = nickname
			needUpdate = true
		}
		if avatar != "" && account.Avatar == "" {
			account.Avatar = avatar
			needUpdate = true
		}
		if needUpdate {
			s.db.WithContext(ctx).Save(&account)
		}
		return &account, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// 账户不存在，创建新账户
	account = types.Account{
		UUID:   generateUUID(),
		Phone:  phone,
		Name:   nickname,
		Avatar: avatar,
		Status: types.AccountStatusActive,
	}
	if err := s.db.WithContext(ctx).Create(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

// ========== Role ==========

func (s *service) GetAccountRoles(ctx context.Context, accountID uint) ([]types.SysRole, error) {
	var roles []types.SysRole
	err := s.db.WithContext(ctx).
		Joins("JOIN sys_account_roles ON sys_account_roles.role_id = sys_roles.id").
		Where("sys_account_roles.account_id = ?", accountID).
		Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}

func (s *service) GetRoleByCode(ctx context.Context, code string) (*types.SysRole, error) {
	var role types.SysRole
	err := s.db.WithContext(ctx).
		Where("code = ? AND tenant_id IS NULL", code).
		First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (s *service) AssignRole(ctx context.Context, accountID, roleID uint, tenantID *uint) error {
	accountRole := &types.SysAccountRole{
		AccountID: accountID,
		RoleID:    roleID,
		TenantID:  tenantID,
	}
	return s.db.WithContext(ctx).Create(accountRole).Error
}

func (s *service) RemoveRole(ctx context.Context, accountID, roleID uint, tenantID *uint) error {
	query := s.db.WithContext(ctx).
		Where("account_id = ? AND role_id = ?", accountID, roleID)
	if tenantID != nil {
		query = query.Where("tenant_id = ?", *tenantID)
	} else {
		query = query.Where("tenant_id IS NULL")
	}
	return query.Delete(&types.SysAccountRole{}).Error
}

// ========== SMS Code ==========

func (s *service) SaveSMSCode(ctx context.Context, code *types.SysSmsCode) error {
	return s.db.WithContext(ctx).Create(code).Error
}

func (s *service) GetValidSMSCode(ctx context.Context, phone, purpose string) (*types.SysSmsCode, error) {
	var code types.SysSmsCode
	err := s.db.WithContext(ctx).
		Where("phone = ? AND purpose = ? AND verified = ? AND expires_at > ?",
			phone, purpose, false, time.Now()).
		Order("created_at DESC").
		First(&code).Error
	if err != nil {
		return nil, err
	}
	return &code, nil
}

func (s *service) MarkSMSCodeVerified(ctx context.Context, id uint) error {
	return s.db.WithContext(ctx).
		Model(&types.SysSmsCode{}).
		Where("id = ?", id).
		Update("verified", true).Error
}

func (s *service) CleanExpiredSMSCodes(ctx context.Context) error {
	return s.db.WithContext(ctx).
		Where("expires_at < ?", time.Now()).
		Delete(&types.SysSmsCode{}).Error
}

func (s *service) GetRecentSMSCode(ctx context.Context, phone, purpose string, within time.Duration) (*types.SysSmsCode, error) {
	var code types.SysSmsCode
	err := s.db.WithContext(ctx).
		Where("phone = ? AND purpose = ? AND created_at > ?",
			phone, purpose, time.Now().Add(-within)).
		Order("created_at DESC").
		First(&code).Error
	if err != nil {
		return nil, err
	}
	return &code, nil
}

// ========== Tenant ==========

func (s *service) GetAccountTenants(ctx context.Context, accountID uint) ([]types.Tenant, error) {
	var tenants []types.Tenant
	err := s.db.WithContext(ctx).
		Joins("JOIN tenant_account_associations ON tenant_account_associations.tenant_id = tenants.id").
		Where("tenant_account_associations.account_id = ? AND tenants.deleted_at IS NULL", accountID).
		Find(&tenants).Error
	if err != nil {
		return nil, err
	}
	return tenants, nil
}

func (s *service) GetTenantByPublicID(ctx context.Context, publicTenantID string) (*types.Tenant, error) {
	var tenant types.Tenant
	err := s.db.WithContext(ctx).
		Where("public_tenant_id = ? AND deleted_at IS NULL", publicTenantID).
		First(&tenant).Error
	if err != nil {
		return nil, err
	}
	return &tenant, nil
}

func (s *service) IsAccountInTenant(ctx context.Context, accountID uint, tenantID uint) (bool, error) {
	var count int64
	err := s.db.WithContext(ctx).
		Model(&types.TenantAccountAssociation{}).
		Where("account_id = ? AND tenant_id = ?", accountID, tenantID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
