package handler

import "github.com/gofiber/fiber/v2"

// ตุ่มเรื่องคำสั่งซื้อ

// ListAllOrders GET /api/admin/orders → 200 {"data": [...]} (admin เท่านั้น)
func (a *Adapter) ListAllOrders(c *fiber.Ctx) error {
	orders, err := a.ports.ServiceLayer.ListAllOrders(c.UserContext())
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": orders})
}
