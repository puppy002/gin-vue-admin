package system

// 组织和用户的关联表
type SysUserOrg struct {
	SysOrgId  uint `gorm:"column:sys_org_id" json:"sysOrgId" form:"sysOrgId"`
	SysUserID uint `gorm:"column:sys_user_id" json:"sysUserID" form:"sysUserID"`
}

// TableName SysUserOrg 表名
func (s *SysUserOrg) TableName() string {
	return "sys_users_orgs"
}
