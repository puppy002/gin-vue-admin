package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// Organization 结构体
// 如果含有time.Time 请自行import time包
type SysOrg struct {
	global.GVA_MODEL
	Name      string    `json:"name" form:"name" gorm:"column:name;comment:组织名称;"`
	ParentID  uint      `json:"parentID" form:"parentID" gorm:"column:parent_id;comment:父节点ID;"`
	Childrens []SysOrg  `json:"childrens" gorm:"-"`
	SysUsers  []SysUser `json:"-" gorm:"many2many:sys_user_org;foreignKey:ID;joinForeignKey:sys_org_id;references:ID;joinReferences:sys_user_id"`
}

// TableName Organization 表名
func (SysOrg) TableName() string {
	return "sys_orgs"
}
