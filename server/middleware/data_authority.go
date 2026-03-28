package middleware

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
)

// DataAuthority 数据权限中间件
func DataAuthority() gin.HandlerFunc {
	return func(c *gin.Context) {
		authorityId := utils.GetUserAuthorityId(c)
		userID := utils.GetUserID(c)

		// 获取角色的数据权限配置
		var dataAuthority system.SysAuthorityData
		err := global.GVA_DB.Where("authority_id = ?", authorityId).First(&dataAuthority).Error

		// 如果没有配置，默认为 Node (无权限)
		authType := utils.Node
		if err == nil {
			authType = dataAuthority.AuthorityType
		}

		// 计算允许访问的组织 ID 列表（支持多组织并集）
		allowedOrgIDs := utils.GetAllowedOrgIDs(userID, authType)

		// 注入上下文
		c.Set("authorityType", authType)
		c.Set("allowedOrgIDs", allowedOrgIDs)

		c.Next()
	}
}
