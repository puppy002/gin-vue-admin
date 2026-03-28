package system

import (
	"context"

	sysModel "github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/service/system"
	"gorm.io/gorm"
)

const initOrderOrg = initOrderAuthority + 1

type initOrg struct{}

// auto run
func init() {
	system.RegisterInit(initOrderOrg, &initOrg{})
}

// 迁移表结构
func (i *initOrg) MigrateTable(ctx context.Context) (context.Context, error) {
	db, ok := ctx.Value("db").(*gorm.DB)
	if !ok {
		return ctx, system.ErrMissingDBContext
	}
	return ctx, db.AutoMigrate(&sysModel.SysOrg{})
}

// 判断表是否创建成功
func (i *initOrg) TableCreated(ctx context.Context) bool {
	db, ok := ctx.Value("db").(*gorm.DB)
	if !ok {
		return false
	}
	return db.Migrator().HasTable(&sysModel.SysOrg{})
}

// 初始化定义
func (i *initOrg) InitializerName() string {
	return sysModel.SysOrg{}.TableName()
}

// 初始化数据
func (i *initOrg) InitializeData(ctx context.Context) (next context.Context, err error) {
	return next, err
}

// 判断数据是否插入成功
func (i *initOrg) DataInserted(ctx context.Context) bool {
	return true
}
