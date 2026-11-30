package tenant

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

// TenantPlugin 对所有包含 tenant_id 列的 GORM Model 自动隔离。
// 公共表不要定义 TenantID 字段；平台租户中心表也不应定义 TenantID。
type TenantPlugin struct{}

func Register(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("nil gorm db")
	}
	return db.Use(&TenantPlugin{})
}

func (p *TenantPlugin) Name() string { return "youlai_tenant_isolation" }

func (p *TenantPlugin) Initialize(db *gorm.DB) error {
	if err := db.Callback().Create().Before("gorm:create").Register("tenant:before_create", beforeCreate); err != nil {
		return err
	}
	if err := db.Callback().Query().Before("gorm:query").Register("tenant:before_query", beforeQuery); err != nil {
		return err
	}
	if err := db.Callback().Update().Before("gorm:update").Register("tenant:before_update", beforeUpdate); err != nil {
		return err
	}
	if err := db.Callback().Delete().Before("gorm:delete").Register("tenant:before_delete", beforeDelete); err != nil {
		return err
	}
	return nil
}

func tenantField(tx *gorm.DB) *schema.Field {
	if tx.Statement == nil || tx.Statement.Schema == nil {
		return nil
	}
	f := tx.Statement.Schema.LookUpField("TenantID")
	if f == nil || f.DBName != "tenant_id" {
		return nil
	}
	return f
}

func currentTenant(tx *gorm.DB) (uint64, error) {
	if tx.Statement == nil {
		return 0, ErrTenantContextMissing
	}
	ctx := tx.Statement.Context
	return TenantIDFromContext(ctx)
}

func beforeCreate(tx *gorm.DB) {
	if tx.Error != nil || tenantField(tx) == nil {
		return
	}
	id, err := currentTenant(tx)
	if err != nil {
		tx.AddError(err)
		return
	}
	// 强制覆盖客户端/业务代码传入的 TenantID，防止伪造归属。
	tx.Statement.SetColumn("TenantID", id)
}

func addTenantWhere(tx *gorm.DB) {
	if tx.Error != nil || tenantField(tx) == nil {
		return
	}
	id, err := currentTenant(tx)
	if err != nil {
		tx.AddError(err)
		return
	}
	tx.Statement.AddClause(clause.Where{Exprs: []clause.Expression{
		clause.Eq{Column: clause.Column{Table: clause.CurrentTable, Name: "tenant_id"}, Value: id},
	}})
}

func beforeQuery(tx *gorm.DB)  { addTenantWhere(tx) }
func beforeUpdate(tx *gorm.DB) { addTenantWhere(tx) }
func beforeDelete(tx *gorm.DB) { addTenantWhere(tx) }

// TenantDB 返回绑定请求上下文的 DB。业务仓储统一使用此方法。
func TenantDB(db *gorm.DB, ctx context.Context) *gorm.DB {
	return db.WithContext(ctx)
}

// TenantScope 供显式查询链使用，作为可读性补充；插件仍会强制注入租户条件。
func TenantScope(ctx context.Context) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		id, err := TenantIDFromContext(ctx)
		if err != nil {
			db.AddError(err)
			return db
		}
		return db.Where("tenant_id = ?", id)
	}
}
