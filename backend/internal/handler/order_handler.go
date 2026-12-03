package handler

import (
	"context"

	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// OrderService คือสิ่งที่ OrderHandler ต้องการจากชั้น service
type OrderService interface {
	ListAll(ctx context.Context) ([]domain.AdminOrder, error)
}

// OrderHandler ตอบเส้นเกี่ยวกับคำสั่งซื้อ
type OrderHandler struct {
	svc OrderService
}

// NewOrderHandler สร้าง OrderHandler
func NewOrderHandler(svc OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

// ListAll GET /api/admin/orders → 200 {"data": [...]} (admin เท่านั้น)
func (h *OrderHandler) ListAll(c *fiber.Ctx) error {
	orders, err := h.svc.ListAll(c.UserContext())
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": orders})
}
