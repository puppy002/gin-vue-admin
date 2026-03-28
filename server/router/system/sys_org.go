package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/middleware"
	"github.com/gin-gonic/gin"
)

type OrgRouter struct{}

func (s *OrgRouter) InitOrgRouter(Router *gin.RouterGroup) {
	orgRouter := Router.Group("org").Use(middleware.OperationRecord())
	orgRouterWithoutRecord := Router.Group("org")
	{
		orgRouter.POST("createOrganization", baseApi.CreateOrganization)   // 新建Organization
		orgRouter.DELETE("deleteOrganization", baseApi.DeleteOrganization) // 删除Organization
		orgRouter.PUT("updateOrganization", baseApi.UpdateOrganization)    // 更新Organization
		orgRouter.PUT("setDataAuthority", baseApi.SetOrgAuthority)         // 设置资源权限
		orgRouter.POST("syncAuthority", baseApi.SyncAuthority)             // 同步角色
		orgRouter.GET("getAuthority", baseApi.GetOrgAuthority)             // 获取资源权限
	}
	{
		orgRouterWithoutRecord.GET("findOrganization", baseApi.FindOrganization)       // 根据ID获取Organization
		orgRouterWithoutRecord.GET("getOrganizationList", baseApi.GetOrganizationList) // 获取Organization列表
		orgRouterWithoutRecord.GET("getOrganizationTree", baseApi.GetOrganizationTree) // 获取Organization树
	}
}
