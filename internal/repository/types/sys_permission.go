package types

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SysPermission 系统权限定义表
type SysPermission struct {
	gorm.Model
	// UUID 唯一标识符
	UUID string `gorm:"column:uuid;size:36;uniqueIndex;not null;COMMENT:'唯一标识符'"`
	// Code 权限代码
	Code string `gorm:"column:code;size:128;uniqueIndex;not null;COMMENT:'权限代码，如 manager:user:list'"`
	// Name 权限名称
	Name string `gorm:"column:name;size:128;not null;COMMENT:'权限名称'"`
	// Module 所属模块
	Module string `gorm:"column:module;size:64;not null;index;COMMENT:'所属模块:user/organization/project/role/dashboard'"`
	// Action 操作类型
	Action string `gorm:"column:action;size:32;not null;COMMENT:'操作类型:list/detail/create/edit/delete/enable/disable'"`
	// Description 权限描述
	Description string `gorm:"column:description;size:256;COMMENT:'权限描述'"`
	// Status 状态
	Status string `gorm:"column:status;size:32;default:'active';COMMENT:'状态:active-启用,disabled-禁用'"`
	// Type 权限类型
	Type string `gorm:"column:type;size:16;default:'api';not null;index;COMMENT:'权限类型:api-接口权限,menu-菜单权限'"`
	// SortOrder 排序权重
	SortOrder int `gorm:"column:sort_order;default:0;COMMENT:'排序权重，数值越小越靠前'"`
}

// TableName 表名
func (SysPermission) TableName() string {
	return "sys_permissions"
}

// TableComment 表注释
func (SysPermission) TableComment() string {
	return "系统权限定义表"
}

// BeforeCreate GORM 钩子，创建前自动生成 UUID
func (p *SysPermission) BeforeCreate(tx *gorm.DB) error {
	if p.UUID == "" {
		p.UUID = uuid.New().String()
	}
	return nil
}

// IsActive 判断权限是否活跃
func (p *SysPermission) IsActive() bool {
	return p.Status == "active"
}

// 权限状态常量
const (
	PermissionStatusActive   = "active"
	PermissionStatusDisabled = "disabled"
)

// 权限类型常量
const (
	PermissionTypeAPI  = "api"
	PermissionTypeMenu = "menu"
)

// 权限模块常量
const (
	PermissionModuleUser         = "user"
	PermissionModuleOrganization = "organization"
	PermissionModuleProject      = "project"
	PermissionModuleRole         = "role"
	PermissionModuleDashboard    = "dashboard"
	PermissionModuleMenu         = "menu"
	PermissionModuleCommon       = "common"
)
