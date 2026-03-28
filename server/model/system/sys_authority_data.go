package system

type SysAuthorityData struct {
	AuthorityID   uint         `json:"authorityID" gorm:"primaryKey;column:authority_id;comment:角色ID;"`
	Authority     SysAuthority `json:"authority"`
	AuthorityType int          `json:"authorityType" gorm:"column:authority_type;comment:角色权限标记;"`
}

func (s SysAuthorityData) TableName() string {
	return "sys_authority_data"
}
