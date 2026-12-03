package handler

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// HealthService คือสิ่งที่ HealthHandler ต้องการจากชั้น service
type HealthService interface {
	Check(ctx context.Context) (domain.Health, error)
}

// HealthHandler ตอบเส้น GET /healthz
type HealthHandler struct {
	svc HealthService
}

// NewHealthHandler สร้าง HealthHandler
func NewHealthHandler(svc HealthService) *HealthHandler {
	return &HealthHandler{svc: svc}
}

// Get เช็กสถานะระบบ ต่อฐานข้อมูลไม่ได้ตอบ 503
func (h *HealthHandler) Get(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 3*time.Second)
	defer cancel()

	health, err := h.svc.Check(ctx)
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "error", "database": "down"})
	}
	return c.JSON(health)
}
