package types

// SysRolePermission 角色-权限关联表
type SysRolePermission struct {
	// RoleID 角色ID
	RoleID uint `gorm:"column:role_id;primaryKey;COMMENT:'角色ID，关联sys_roles表'"`
	// PermissionID 权限ID
	PermissionID uint `gorm:"column:permission_id;primaryKey;COMMENT:'权限ID，关联sys_permissions表'"`
}

// TableName 表名
func (SysRolePermission) TableName() string {
	return "sys_role_permissions"
}

// TableComment 表注释
func (SysRolePermission) TableComment() string {
	return "角色与权限多对多关联表"
}
