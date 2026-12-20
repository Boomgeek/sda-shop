package service

import (
	"context"
	"strings"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ตุ่มเรื่องสินค้า

// ListProducts คืนสินค้าหนึ่งหน้าตามตัวกรอง พร้อมจำนวนทั้งหมด
func (a *Adapter) ListProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int, error) {
	f.Category = strings.TrimSpace(f.Category)
	f.Query = strings.TrimSpace(f.Query)
	return a.ports.StorageLayer.ListProducts(ctx, f)
}

// ListFeaturedProducts คืนสินค้าแนะนำสำหรับหน้าแรก
func (a *Adapter) ListFeaturedProducts(ctx context.Context) ([]domain.Product, error) {
	return a.ports.StorageLayer.ListFeaturedProducts(ctx)
}
