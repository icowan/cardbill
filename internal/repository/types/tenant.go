package types

import "gorm.io/gorm"

// Tenant 租户表。
type Tenant struct {
	gorm.Model
	// PublicTenantID 对外公开的租户唯一标识符。
	PublicTenantID string `gorm:"column:public_tenant_id;size:36;uniqueIndex;not null;COMMENT:'对外公开的租户唯一标识符'"`
	// Name 租户名称。
	Name string `gorm:"column:name;size:128;not null;COMMENT:'租户名称'"`
	// Icon 租户图标 URL。
	Icon string `gorm:"column:icon;size:512;COMMENT:'租户图标URL'"`
	// Status 租户状态。
	Status string `gorm:"column:status;size:32;not null;default:'active';COMMENT:'状态:active-启用,disabled-禁用'"`
}

// TableName 表名。
func (Tenant) TableName() string {
	return "tenants"
}

// TableComment 表注释。
func (Tenant) TableComment() string {
	return "租户表"
}

// TenantAccountAssociation 租户与账户关联表。
type TenantAccountAssociation struct {
	// TenantID 租户 ID。
	TenantID uint `gorm:"column:tenant_id;primaryKey;COMMENT:'租户ID，关联tenants表'"`
	// AccountID 账户 ID。
	AccountID uint `gorm:"column:account_id;primaryKey;COMMENT:'账户ID，关联accounts表'"`
}

// TableName 表名。
func (TenantAccountAssociation) TableName() string {
	return "tenant_account_associations"
}

// TableComment 表注释。
func (TenantAccountAssociation) TableComment() string {
	return "租户与账户关联表"
}
