package service

import (
	"context"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ตุ่มเรื่องหมวดหมู่

// ListCategories คืนหมวดหมู่ทั้งหมด ยังไม่มีกฎของร้านเพิ่ม จึงส่งต่อจาก storage ตรง ๆ
func (a *Adapter) ListCategories(ctx context.Context) ([]domain.Category, error) {
	// categories, err := a.ports.StorageLayer.ListCategories(ctx)
	// return categories, err
	return a.ports.StorageLayer.ListCategories(ctx)
}
