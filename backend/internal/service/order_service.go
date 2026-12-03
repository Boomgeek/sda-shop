package service

import (
	"context"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// OrderRepository คือสิ่งที่ OrderService ต้องการจากตาราง orders
type OrderRepository interface {
	ListAll(ctx context.Context) ([]domain.AdminOrder, error)
}

// OrderService ดูแลเรื่องคำสั่งซื้อ
type OrderService struct {
	orders OrderRepository
}

// NewOrderService สร้าง OrderService
func NewOrderService(orders OrderRepository) *OrderService {
	return &OrderService{orders: orders}
}

// ListAll คืนคำสั่งซื้อของทุกคนสำหรับหน้าหลังร้าน
// ไม่มีคำสั่งซื้อเลยก็คืน slice ว่าง (JSON เป็น [] ไม่ใช่ null)
func (s *OrderService) ListAll(ctx context.Context) ([]domain.AdminOrder, error) {
	orders, err := s.orders.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	if orders == nil {
		orders = []domain.AdminOrder{}
	}
	return orders, nil
}
