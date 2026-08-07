package types

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SysRole 系统角色表
type SysRole struct {
	gorm.Model
	// UUID 唯一标识符
	UUID string `gorm:"column:uuid;size:36;uniqueIndex;not null;COMMENT:'唯一标识符'"`
	// Code 角色代码
	Code string `gorm:"column:code;size:64;uniqueIndex:idx_role_code_tenant;not null;COMMENT:'角色代码，同一租户下唯一'"`
	// Name 角色名称
	Name string `gorm:"column:name;size:64;not null;COMMENT:'角色名称'"`
	// Description 角色描述
	Description string `gorm:"column:description;size:256;COMMENT:'角色描述'"`
	// TenantID 租户ID
	TenantID *uint `gorm:"column:tenant_id;uniqueIndex:idx_role_code_tenant;COMMENT:'租户ID，NULL表示全局角色，关联tenants表'"`
	// Status 状态
	Status string `gorm:"column:status;size:32;default:'active';COMMENT:'状态:active-启用,disabled-禁用'"`
	// SuperAdmin 是否超级管理员
	SuperAdmin bool `gorm:"column:is_super_admin;default:false;COMMENT:'是否超级管理员角色'"`

	// 关联
	Tenant *Tenant `gorm:"foreignKey:TenantID"`
}

// TableName 表名
func (SysRole) TableName() string {
	return "sys_roles"
}

// TableComment 表注释
func (SysRole) TableComment() string {
	return "系统角色表"
}

// IsActive 判断角色是否活跃
func (r *SysRole) IsActive() bool {
	return r.Status == "active"
}

// IsSuperAdmin 判断是否超级管理员角色
func (r *SysRole) IsSuperAdmin() bool {
	return r.SuperAdmin
}

// BeforeCreate GORM 钩子，创建前自动生成 UUID
func (r *SysRole) BeforeCreate(tx *gorm.DB) error {
	if r.UUID == "" {
		r.UUID = uuid.New().String()
	}
	return nil
}

// 预定义角色代码
const (
	RoleCodeSuperAdmin = "super_admin" // 平台超管：无任何限制
	RoleCodeAdmin      = "admin"       // 普通管理员：只读权限，不可查看用户信息和项目对话
	RoleCodeOrgAdmin   = "org_admin"   // 机构管理员：管理本机构成员
	RoleCodeOrgMember  = "org_member"  // 机构成员：查看本机构项目和标记，无管理权限
	RoleCodeUser       = "user"        // 普通用户（C端）：默认角色，无机构和管理端权限
)
