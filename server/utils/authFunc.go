package utils

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

// uint 去重方法
func Uniq(array []uint) []uint {
	var uintMap = make(map[uint]bool)
	var res []uint
	for _, u := range array {
		if !uintMap[u] {
			uintMap[u] = true
			res = append(res, u)
		}
	}
	return res
}

const (
	Node    = 0 // 无资源权限
	Self    = 1 // 仅自己
	Current = 2 // 当前部门
	Deep    = 3 // 当前部门及以下
	All     = 4 // 所有
)

// 获取当前部门ID
func GetSelfOrg(id uint) []uint {
	var orgUser []system.SysUserOrg
	err := global.GVA_DB.Find(&orgUser, "sys_user_id = ?", id).Error
	if err != nil {
		return []uint{}
	}
	var orgId []uint
	for _, m := range orgUser {
		orgId = append(orgId, m.SysOrgId)
	}
	return Uniq(orgId)
}

// 获取所有部门
func GetAllOrg() []system.SysOrg {
	var orgUser []system.SysOrg
	err := global.GVA_DB.Find(&orgUser).Error
	if err != nil {
		return []system.SysOrg{}
	}
	return orgUser
}

// 获取所有部门ID
func GetAllOrgID() []uint {
	orgUser := GetAllOrg()
	if len(orgUser) == 0 {
		return []uint{}
	}
	var orgids []uint
	for _, org := range orgUser {
		orgids = append(orgids, org.ID)
	}
	return Uniq(orgids)
}

// 获取当前部门及以下部门的递归方法
func findChildren(ids []uint, orgs []system.SysOrg) []uint {
	var idsMap = make(map[uint]bool)
	var resIDs []uint
	for _, id := range ids {
		idsMap[id] = true
	}
	for _, org := range orgs {
		if idsMap[org.ParentID] {
			resIDs = append(resIDs, org.ID)
		}
	}
	if len(resIDs) == 0 {
		resIDs = append(resIDs, ids...)
		return resIDs
	}
	dids := findChildren(resIDs, orgs)
	resIDs = append(resIDs, ids...)
	resIDs = append(resIDs, dids...)
	return resIDs
}

// 获取指定组织及以下所有子组织的ID
func GetDeepOrgByOrgID(orgID uint) []uint {
	if orgID == 0 {
		return []uint{}
	}
	orgs := GetAllOrg()
	if len(orgs) == 0 {
		return []uint{orgID}
	}

	var result []uint
	findChildrenByOrgID(orgID, orgs, &result)
	result = append([]uint{orgID}, result...) // 将当前组织ID放在前面
	return Uniq(result)
}

// 递归查找子组织的辅助函数
func findChildrenByOrgID(parentID uint, orgs []system.SysOrg, result *[]uint) {
	for _, org := range orgs {
		if org.ParentID == parentID {
			*result = append(*result, org.ID)
			findChildrenByOrgID(org.ID, orgs, result)
		}
	}
}

// 获取当前部门的用户id
func GetCurrentUserIDs(id uint) []uint {
	orgId := GetSelfOrg(id)
	if len(orgId) == 0 {
		return []uint{}
	}
	return GetUsersByOrgIds(orgId)
}

// 根据部门获取部门下用户ID
func GetUsersByOrgIds(orgIds []uint) []uint {
	var orgUser []system.SysUserOrg
	err := global.GVA_DB.Find(&orgUser, "sys_org_id in (?)", orgIds).Error
	if err != nil {
		return []uint{}
	}
	var userIDS []uint
	for _, m := range orgUser {
		userIDS = append(userIDS, m.SysUserID)
	}
	return Uniq(userIDS)
}

// 获取所有用户ID
func GetAllUserIDs() []uint {
	var users []system.SysUser
	err := global.GVA_DB.Find(&users).Error
	if err != nil {
		return []uint{}
	}
	var usersID []uint
	for _, sysUser := range users {
		usersID = append(usersID, sysUser.ID)
	}
	return Uniq(usersID)
}

func GetBoolPointer(t bool) *bool {
	return &t
}

// GetAllowedOrgIDs 获取允许访问的组织ID列表（并集计算）
func GetAllowedOrgIDs(userID uint, authType int) []uint {
	// 1. 获取该用户关联的所有组织
	userOrgs := GetSelfOrg(userID)
	if len(userOrgs) == 0 && authType != All {
		return []uint{}
	}

	var finalIDs []uint
	switch authType {
	case Node: // 无资源权限
		return []uint{}
	case Self: // 仅自己 (返回空，业务层处理)
		return []uint{}
	case Current: // 当前所有部门
		finalIDs = userOrgs
	case Deep: // 当前所有部门及以下
		for _, orgID := range userOrgs {
			finalIDs = append(finalIDs, GetDeepOrgByOrgID(orgID)...)
		}
	case All: // 所有
		return GetAllOrgID()
	}

	return Uniq(finalIDs)
}
