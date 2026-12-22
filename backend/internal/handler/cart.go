package handler

import (
	"github.com/gofiber/fiber/v2"
)

// ตุ่มเรื่องตะกร้า (ทุกเส้นต้องผ่าน RequireAuth มาก่อน)

// GetCart GET /api/cart → 200 {"data": {"items": [...], "total_satang": ...}}
func (a *Adapter) GetCart(c *fiber.Ctx) error {
	claims, ok := claimsFrom(c)
	if !ok {
		return WriteError(c, fiber.StatusUnauthorized, "unauthorized", "กรุณาเข้าสู่ระบบ")
	}

	cart, err := a.ports.ServiceLayer.GetCart(c.UserContext(), claims.UserID)
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": cart})
}
