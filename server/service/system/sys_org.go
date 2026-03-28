package system

import (
	"errors"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	system "github.com/flipped-aurora/gin-vue-admin/server/model/system"
	systemReq "github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"gorm.io/gorm"
)

var ErrOrgExistence = errors.New("存在相同组织id")

type OrgService struct {
}

var OrgServiceApp = new(OrgService)

// CreateOrganization 创建Organization记录
// Author [puppy002](https://github.com/puppy002)
func (orgService *OrgService) CreateOrganization(o system.SysOrg) (org system.SysOrg, err error) {
	if err = global.GVA_DB.Where("id = ?", o.ID).First(&system.SysOrg{}).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		return o, ErrOrgExistence
	}

	e := global.GVA_DB.Transaction(func(tx *gorm.DB) error {

		if err = tx.Create(&o).Error; err != nil {
			return err
		}
		return nil
	})
	return o, e
}

// DeleteOrganization 删除Organization记录
// Author [puppy002](https://github.com/puppy002)
func (orgService *OrgService) DeleteOrganization(org *system.SysOrg) (err error) {
	// 检查是否存在子组织
	var childCount int64
	global.GVA_DB.Model(&system.SysOrg{}).Where("parent_id = ?", org.ID).Count(&childCount)
	if childCount > 0 {
		return errors.New("此组织存在子组织，不允许删除")
	}

	// 检查是否有用户关联（包括主组织和关联组织）
	var userCount int64
	// 检查主组织关联
	global.GVA_DB.Model(&system.SysUser{}).Where("sys_org_id = ?", org.ID).Count(&userCount)
	if userCount > 0 {
		return errors.New("此组织有主关联用户，禁止删除")
	}

	// 检查多组织关联表
	global.GVA_DB.Model(&system.SysUserOrg{}).Where("sys_org_id = ?", org.ID).Count(&userCount)
	if userCount > 0 {
		return errors.New("此组织有关联用户，禁止删除")
	}

	return global.GVA_DB.Delete(&system.SysOrg{}, "id = ?", org.ID).Error
}

// UpdateOrganization 更新Organization记录
// Author [puppy002](https://github.com/puppy002)
func (orgService *OrgService) UpdateOrganization(org system.SysOrg) (err error) {
	var updatesmap = make(map[string]interface{})
	updatesmap["Name"] = org.Name
	updatesmap["ParentID"] = org.ParentID
	err = global.GVA_DB.Model(&system.SysOrg{}).Where("id = ?", org.ID).Updates(updatesmap).Error
	return err
}

// GetOrganization 根据id获取Organization记录
// Author [puppy002](https://github.com/puppy002)
func (orgService *OrgService) GetOrganization(id uint) (org system.SysOrg, err error) {
	err = global.GVA_DB.Where("id = ?", id).First(&org).Error
	return
}

// GetOrganizationInfoList 分页获取Organization记录
// Author [puppy002](https://github.com/puppy002)
func (orgService *OrgService) GetOrganizationInfoList(info systemReq.SysOrgSearch) (list interface{}, total int64, err error) {
	// 创建db
	db := global.GVA_DB.Model(&system.SysOrg{})
	var orgs []system.SysOrg
	// 如果有条件搜索 下方会自动创建搜索语句
	db = db.Where("parent_id = ?", info.ParentID)
	if info.Name != "" {
		db = db.Where("name LIKE ?", "%"+info.Name+"%")
	}
	err = db.Count(&total).Error
	if err != nil {
		return
	}
	err = db.Find(&orgs).Error
	return orgs, total, err
}

func (orgService *OrgService) GetOrganizationTree() (OrgTree []system.SysOrg, err error) {
	var all []system.SysOrg
	err = global.GVA_DB.Find(&all).Error
	if err != nil {
		return
	}
	fmtOrgTree := orgService.fmtOrgTree(all, 0)
	return fmtOrgTree, err
}

func (orgService *OrgService) fmtOrgTree(orgs []system.SysOrg, pid uint) (tree []system.SysOrg) {
	// 递归格式化组织树
	for _, org := range orgs {
		if org.ParentID == pid {
			org.Childrens = orgService.fmtOrgTree(orgs, org.ID)
			tree = append(tree, org)
		}
	}
	return tree
}

func (orgService *OrgService) SetOrgUserAdmin(id uint, flag bool) (err error) {
	return nil
}

func (orgService *OrgService) SetOrgAuthority(authID uint, authorityType int) (err error) {
	// 1. 验证角色是否存在
	var authCount int64
	if err := global.GVA_DB.Model(&system.SysAuthority{}).Where("authority_id = ?", authID).Count(&authCount).Error; err != nil {
		return err
	}
	if authCount == 0 {
		return errors.New("角色不存在")
	}

	// 2. 验证权限类型是否合法 (0-4)
	if authorityType < utils.Node || authorityType > utils.All {
		return errors.New("无效的权限类型")
	}

	return global.GVA_DB.Save(&system.SysAuthorityData{
		AuthorityID:   authID,
		AuthorityType: authorityType,
	}).Error
}

func (orgService *OrgService) GetOrgAuthority() (authorityData []system.SysAuthorityData, err error) {
	err = global.GVA_DB.Preload("Authority").Find(&authorityData).Error
	return authorityData, err
}

func (orgService *OrgService) SyncAuthority() (err error) {
	var authData []system.SysAuthority
	var auth []system.SysAuthorityData
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var idMap = make(map[uint]*bool)
		err := tx.Find(&authData).Error
		if err != nil {
			return err
		}
		for _, datum := range authData {
			idMap[datum.AuthorityId] = utils.GetBoolPointer(true)
		}
		err = tx.Find(&auth).Error
		if err != nil {
			return err
		}
		for _, datum := range auth {
			if idMap[datum.AuthorityID] != nil {
				idMap[datum.AuthorityID] = utils.GetBoolPointer(false)
			} else {
				idMap[datum.AuthorityID] = nil
			}

		}
		var ayncData []system.SysAuthorityData
		var deleteAuth []system.SysAuthorityData

		for k, _ := range idMap {
			if idMap[k] != nil && *idMap[k] {
				ayncData = append(ayncData, system.SysAuthorityData{
					AuthorityID:   k,
					AuthorityType: 0,
				})
			}
			if idMap[k] == nil {
				deleteAuth = append(deleteAuth, system.SysAuthorityData{
					AuthorityID:   k,
					AuthorityType: 0,
				})
			}
		}
		if len(ayncData) > 0 || len(deleteAuth) > 0 {
			if len(ayncData) > 0 {
				err := tx.Create(&ayncData).Error

				if err != nil {
					return err
				}
			}

			if len(deleteAuth) > 0 {
				var deleteAuthIds []uint
				for i := range deleteAuth {
					deleteAuthIds = append(deleteAuthIds, deleteAuth[i].AuthorityID)
				}
				err = tx.Delete(&deleteAuth, "authority_id in (?)", deleteAuthIds).Error
				if err != nil {
					return err
				}
			}
			return nil
		} else {
			return errors.New("当前无需同步")
		}
	})
}

func (orgService *OrgService) DeleteOrgUser(ids []uint, orgID uint) (err error) {
	return global.GVA_DB.Where("sys_user_id in (?) and organization_id = ?", ids, orgID).Delete(&[]system.SysUserOrg{}).Error
}

// CreateOrgUser 创建用户组织关联
func (orgService *OrgService) CreateOrgUser(userID, orgID uint) (err error) {
	userOrg := system.SysUserOrg{
		SysUserID: userID,
		SysOrgId:  orgID,
	}
	return global.GVA_DB.Create(&userOrg).Error
}

// DeleteOrgUserByUserAndOrg 删除指定用户和组织的关联
func (orgService *OrgService) DeleteOrgUserByUserAndOrg(userID, orgID uint) (err error) {
	return global.GVA_DB.Where("sys_user_id = ? and sys_org_id = ?", userID, orgID).Delete(&system.SysUserOrg{}).Error
}

// FindOrgUserAll 查找用户的所有组织
func (orgService *OrgService) FindOrgUserAll(userID uint) (orgs []system.SysOrg, err error) {
	err = global.GVA_DB.Joins("JOIN sys_user_org ON sys_orgs.id = sys_user_org.sys_org_id").
		Where("sys_user_org.sys_user_id = ?", userID).
		Find(&orgs).Error
	return orgs, err
}

func (orgService *OrgService) TransferOrgUser(ids []uint, orgID, toOrgID uint) (err error) {

	return nil

}
