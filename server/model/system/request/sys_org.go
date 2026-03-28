package request

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

// 查询组织列表
type SysOrgSearch struct {
	system.SysOrg
	request.PageInfo
}

// 查询组织的用户列表
type SysUserOrgSearch struct {
	system.SysUserOrg
	UserName string `json:"userName" form:"userName"`
	request.PageInfo
}

// 注册一个新组织
type SysOrgReq struct {
	system.SysOrg
}
