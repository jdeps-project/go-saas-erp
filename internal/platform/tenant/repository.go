package tenant

import (
	"context"

	"gorm.io/gorm"
)

type Repository struct{ DB *gorm.DB }

func (r *Repository) Create(ctx context.Context, t *Tenant) error {
	return r.DB.WithContext(ctx).Create(t).Error
}

func (r *Repository) GetByID(ctx context.Context, id uint64) (*Tenant, error) {
	var t Tenant
	err := r.DB.WithContext(ctx).First(&t, id).Error
	return &t, err
}

func (r *Repository) List(ctx context.Context, page, pageSize int, keyword string) ([]Tenant, int64, error) {
	if page < 1 { page = 1 }
	if pageSize < 1 { pageSize = 10 }
	if pageSize > 100 { pageSize = 100 }
	q := r.DB.WithContext(ctx).Model(&Tenant{})
	if keyword != "" {
		q = q.Where("tenant_code LIKE ? OR tenant_name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil { return nil, 0, err }
	var rows []Tenant
	err := q.Order("id DESC").Offset((page-1)*pageSize).Limit(pageSize).Find(&rows).Error
	return rows, total, err
}

func (r *Repository) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	return r.DB.WithContext(ctx).Model(&Tenant{}).Where("id = ?", id).Update("status", status).Error
}
