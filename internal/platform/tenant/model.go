package tenant

import "time"

type Tenant struct {
	ID           uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantCode   string     `gorm:"size:64;not null;uniqueIndex" json:"tenantCode"`
	TenantName   string     `gorm:"size:128;not null" json:"tenantName"`
	TenantType   string     `gorm:"size:32;not null;default:LOGISTICS" json:"tenantType"`
	ContactName  string     `gorm:"size:64" json:"contactName"`
	ContactPhone string     `gorm:"size:32" json:"contactPhone"`
	Email        string     `gorm:"size:128" json:"email"`
	PlanID       *uint64    `json:"planId"`
	Status       int8       `gorm:"not null;default:1" json:"status"`
	ExpireTime   *time.Time `json:"expireTime"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	DeletedAt    *time.Time `gorm:"index" json:"-"`
}

func (Tenant) TableName() string { return "sys_tenant" }

type TenantPlan struct {
	ID              uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	PlanCode        string    `gorm:"size:64;not null;uniqueIndex" json:"planCode"`
	PlanName        string    `gorm:"size:128;not null" json:"planName"`
	MaxUsers        int       `gorm:"not null;default:20" json:"maxUsers"`
	MaxWarehouses   int       `gorm:"not null;default:5" json:"maxWarehouses"`
	MaxStorageBytes int64     `gorm:"not null;default:10737418240" json:"maxStorageBytes"`
	Status          int8      `gorm:"not null;default:1" json:"status"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

func (TenantPlan) TableName() string { return "sys_tenant_plan" }

type TenantConfig struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID  uint64    `gorm:"not null;uniqueIndex:uk_tenant_config" json:"tenantId"`
	ConfigKey string    `gorm:"size:128;not null;uniqueIndex:uk_tenant_config" json:"configKey"`
	ConfigVal string    `gorm:"type:text" json:"configVal"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (TenantConfig) TableName() string { return "sys_tenant_config" }
