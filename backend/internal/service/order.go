package service

import (
	"context"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ตุ่มเรื่องคำสั่งซื้อ

// ListAllOrders คืนคำสั่งซื้อของทุกคนสำหรับหน้าหลังร้าน
// ไม่มีคำสั่งซื้อเลยก็คืน slice ว่าง (JSON เป็น [] ไม่ใช่ null)
func (a *Adapter) ListAllOrders(ctx context.Context) ([]domain.AdminOrder, error) {
	orders, err := a.ports.StorageLayer.ListAllOrders(ctx)
	if err != nil {
		return nil, err
	}
	if orders == nil {
		orders = []domain.AdminOrder{}
	}
	return orders, nil
}
