package handler

import "github.com/gofiber/fiber/v2"

// ตุ่มเรื่องหมวดหมู่

// ListCategories GET /api/categories → 200 {"data": [...]}
func (a *Adapter) ListCategories(c *fiber.Ctx) error {
	categories, err := a.ports.ServiceLayer.ListCategories(c.UserContext())
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": categories})
}
