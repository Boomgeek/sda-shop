package handler

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
)

// ตุ่มเรื่องสถานะระบบ

// GetHealth GET /healthz เช็กสถานะระบบ ต่อฐานข้อมูลไม่ได้ตอบ 503
func (a *Adapter) GetHealth(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), 3*time.Second)
	defer cancel()

	health, err := a.ports.ServiceLayer.CheckHealth(ctx)
	if err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "error", "database": "down"})
	}
	return c.JSON(fiber.Map{"data": health})
}
