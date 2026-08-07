package types

// SysAccountRole 账户-角色关联表
type SysAccountRole struct {
	// AccountID 账户ID
	AccountID uint `gorm:"column:account_id;primaryKey;COMMENT:'账户ID，关联accounts表'"`
	// RoleID 角色ID
	RoleID uint `gorm:"column:role_id;primaryKey;COMMENT:'角色ID，关联sys_roles表'"`
	// TenantID 租户ID
	TenantID *uint `gorm:"column:tenant_id;COMMENT:'租户ID，NULL表示全局角色，关联tenants表'"`
}

// TableName 表名
func (SysAccountRole) TableName() string {
	return "sys_account_roles"
}

// TableComment 表注释
func (SysAccountRole) TableComment() string {
	return "系统账户与角色多对多关联表"
}
