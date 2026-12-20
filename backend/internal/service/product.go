package service

import (
	"context"
	"errors"
	"strings"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// error ที่ handler ต้องแปลงเป็น HTTP status
var (
	// ErrProductNotFound ไม่พบสินค้า
	ErrProductNotFound = errors.New("ไม่พบสินค้า")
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

// GetProductBySlug คืนสินค้าหนึ่งชิ้นจาก slug ไม่พบคืน ErrProductNotFound
func (a *Adapter) GetProductBySlug(ctx context.Context, slug string) (domain.Product, error) {
	p, err := a.ports.StorageLayer.FindProductBySlug(ctx, slug)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Product{}, ErrProductNotFound
	}
	return p, err
}
