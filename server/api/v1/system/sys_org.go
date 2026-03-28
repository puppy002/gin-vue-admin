package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	systemReq "github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CreateOrganization 创建Organization
// @Tags Organization
// @Summary 创建Organization
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body system.SysOrg true "创建Organization"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /org/createOrganization [post]
func (orgApi *BaseApi) CreateOrganization(c *gin.Context) {
	var org system.SysOrg
	_ = c.ShouldBindJSON(&org)
	if _, err := orgService.CreateOrganization(org); err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("创建失败", c)
	} else {
		response.OkWithMessage("创建成功", c)
	}
}

// DeleteOrganization 删除Organization
// @Tags Organization
// @Summary 删除Organization
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body system.SysOrg true "删除Organization"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /org/deleteOrganization [delete]
func (orgApi *BaseApi) DeleteOrganization(c *gin.Context) {
	var org system.SysOrg
	_ = c.ShouldBindJSON(&org)
	if err := orgService.DeleteOrganization(&org); err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
	} else {
		response.OkWithMessage("删除成功", c)
	}
}

// FindOrgUserAll 查找用户的所有组织
// @Tags Organization
// @Summary 查找用户的所有组织
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query system.SysUserOrg true "查找用户的所有组织"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /org/findOrgUserAll [get]
func (orgApi *BaseApi) FindOrgUserAll(c *gin.Context) {
	var userOrg system.SysUserOrg
	err := c.ShouldBindQuery(&userOrg)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if orgs, err := orgService.FindOrgUserAll(userOrg.SysUserID); err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败", c)
	} else {
		response.OkWithData(orgs, c)
	}
}

// UpdateOrganization 更新Organization
// @Tags Organization
// @Summary 更新Organization
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body system.SysOrg true "更新Organization"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"更新成功"}"
// @Router /org/updateOrganization [put]
func (orgApi *BaseApi) UpdateOrganization(c *gin.Context) {
	var org system.SysOrg
	_ = c.ShouldBindJSON(&org)
	if err := orgService.UpdateOrganization(org); err != nil {
		global.GVA_LOG.Error("更新失败!", zap.Error(err))
		response.FailWithMessage("更新失败", c)
	} else {
		response.OkWithMessage("更新成功", c)
	}
}

// FindOrganization 用id查询Organization
// @Tags Organization
// @Summary 用id查询Organization
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query system.SysOrg true "用id查询Organization"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"查询成功"}"
// @Router /org/findOrganization [get]
func (orgApi *BaseApi) FindOrganization(c *gin.Context) {
	var org system.SysOrg
	_ = c.ShouldBindQuery(&org)
	if reorg, err := orgService.GetOrganization(org.ID); err != nil {
		global.GVA_LOG.Error("查询失败!", zap.Error(err))
		response.FailWithMessage("查询失败", c)
	} else {
		response.OkWithData(gin.H{"reorg": reorg}, c)
	}
}

// GetOrganizationList 分页获取Organization列表
// @Tags Organization
// @Summary 分页获取Organization列表
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query systemReq.OrganizationSearch true "分页获取Organization列表"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /org/getOrganizationList [get]
func (orgApi *BaseApi) GetOrganizationList(c *gin.Context) {
	var pageInfo systemReq.SysOrgSearch
	_ = c.ShouldBindQuery(&pageInfo)
	if list, total, err := orgService.GetOrganizationInfoList(pageInfo); err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败", c)
	} else {
		response.OkWithDetailed(response.PageResult{
			List:     list,
			Total:    total,
			Page:     pageInfo.Page,
			PageSize: pageInfo.PageSize,
		}, "获取成功", c)
	}
}

// GetOrganizationList 获取Organization树
// @Tags Organization
// @Summary 获取Organization树
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data query systemReq.OrganizationSearch true "获取Organization树"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /org/getOrganizationTree [get]
func (orgApi *BaseApi) GetOrganizationTree(c *gin.Context) {
	if tree, err := orgService.GetOrganizationTree(); err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败", c)
	} else {
		response.OkWithDetailed(tree, "获取成功", c)
	}
}

// func (orgApi *BaseApi) SetOrgUserAdmin(c *gin.Context) {
// 	var orgUser system.SysOrgUser
// 	c.ShouldBindJSON(&orgUser)
// 	if err := orgService.SetOrgUserAdmin(orgUser.SysUserID, orgUser.IsAdmin); err != nil {
// 		global.GVA_LOG.Error("设置失败!", zap.Error(err))
// 		response.FailWithMessage("设置失败", c)
// 	} else {
// 		response.OkWithMessage("设置成功", c)
// 	}
// }

// SetOrgAuthority 设置组织数据权限
// @Tags Organization
// @Summary 设置组织数据权限
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body system.SysAuthorityData true "设置组织数据权限"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"设置成功"}"
// @Router /org/setDataAuthority [put]
func (orgApi *BaseApi) SetOrgAuthority(c *gin.Context) {
	var auth system.SysAuthorityData
	err := c.ShouldBindJSON(&auth)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := orgService.SetOrgAuthority(auth.AuthorityID, auth.AuthorityType); err != nil {
		global.GVA_LOG.Error("设置失败!", zap.Error(err))
		response.FailWithMessage("设置失败", c)
	} else {
		response.OkWithMessage("设置成功", c)
	}
}

// GetOrgAuthority 获取组织数据权限列表
// @Tags Organization
// @Summary 获取组织数据权限列表
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Success 200 {string} string "{"success":true,"data":{},"msg":"获取成功"}"
// @Router /org/getAuthority [get]
func (orgApi *BaseApi) GetOrgAuthority(c *gin.Context) {
	if authorityData, err := orgService.GetOrgAuthority(); err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败", c)
	} else {
		response.OkWithData(authorityData, c)
	}
}

// SyncAuthority 同步组织数据权限角色
// @Tags Organization
// @Summary 同步组织数据权限角色
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Success 200 {string} string "{"success":true,"data":{},"msg":"同步成功"}"
// @Router /org/syncAuthority [post]
func (orgApi *BaseApi) SyncAuthority(c *gin.Context) {
	if err := orgService.SyncAuthority(); err != nil {
		global.GVA_LOG.Error("同步失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
	} else {
		response.OkWithMessage("同步成功", c)
	}
}

// func (orgApi *BaseApi) DeleteOrgUser(c *gin.Context) {
// 	var orgUser system.OrgUserReq
// 	c.ShouldBindJSON(&orgUser)
// 	if err := orgService.DeleteOrgUser(orgUser.SysUserIDS, orgUser.OrganizationID); err != nil {
// 		global.GVA_LOG.Error("删除失败!", zap.Error(err))
// 		response.FailWithMessage("删除失败", c)
// 	} else {
// 		response.OkWithMessage("删除成功", c)
// 	}
// }

// func (orgApi *BaseApi) TransferOrgUser(c *gin.Context) {
// 	var orgUser system.OrgUserReq
// 	c.ShouldBindJSON(&orgUser)
// 	if err := orgService.TransferOrgUser(orgUser.SysUserIDS, orgUser.OrganizationID, orgUser.ToOrganizationID); err != nil {
// 		global.GVA_LOG.Error("转移失败!", zap.Error(err))
// 		response.FailWithMessage("转移失败", c)
// 	} else {
// 		response.OkWithMessage("转移成功", c)
// 	}
// }

// CreateOrgUser 创建用户组织关联
// @Tags Organization
// @Summary 创建用户组织关联
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body system.SysUserOrg true "创建用户组织关联"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"创建成功"}"
// @Router /org/createOrgUser [post]
func (orgApi *BaseApi) CreateOrgUser(c *gin.Context) {
	var req struct {
		SysUserID      uint `json:"sysUserID"`
		OrganizationID uint `json:"organizationID"`
	}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := orgService.CreateOrgUser(req.SysUserID, req.OrganizationID); err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("创建失败", c)
	} else {
		response.OkWithMessage("创建成功", c)
	}
}

// DeleteOrgUser 删除用户组织关联
// @Tags Organization
// @Summary 删除用户组织关联
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body system.SysUserOrg true "删除用户组织关联"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"删除成功"}"
// @Router /org/deleteOrgUser [delete]
func (orgApi *BaseApi) DeleteOrgUser(c *gin.Context) {
	var req struct {
		SysUserID      uint `json:"sysUserID"`
		OrganizationID uint `json:"organizationID"`
	}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := orgService.DeleteOrgUserByUserAndOrg(req.SysUserID, req.OrganizationID); err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败", c)
	} else {
		response.OkWithMessage("删除成功", c)
	}
}
