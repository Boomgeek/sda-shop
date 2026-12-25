package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/superdev-tech/sda-shop/backend/internal/service"
)

// ตุ่มเรื่องคำสั่งซื้อ

// ListAllOrders GET /api/admin/orders → 200 {"data": [...]} (admin เท่านั้น)
func (a *Adapter) ListAllOrders(c *fiber.Ctx) error {
	orders, err := a.ports.ServiceLayer.ListAllOrders(c.UserContext())
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": orders})
}

// CreateOrder POST /api/orders → 201 {"data": order} (สร้างจากของในตะกร้า ไม่ต้องส่ง body)
func (a *Adapter) CreateOrder(c *fiber.Ctx) error {
	claims, ok := claimsFrom(c)
	if !ok {
		return WriteError(c, fiber.StatusUnauthorized, "unauthorized", "กรุณาเข้าสู่ระบบ")
	}

	order, err := a.ports.ServiceLayer.CreateOrder(c.UserContext(), claims.UserID)
	switch {
	case errors.Is(err, service.ErrCartEmpty):
		return WriteError(c, fiber.StatusBadRequest, "cart_empty", "ตะกร้าว่าง ใส่สินค้าก่อนสั่งซื้อ")
	case errors.Is(err, service.ErrOutOfStock):
		return WriteError(c, fiber.StatusConflict, "out_of_stock", "สินค้าบางชิ้นในตะกร้ามีสต็อกไม่พอแล้ว")
	case err != nil:
		return internalError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": order})
}

// ListMyOrders GET /api/orders → 200 {"data": [...]} เฉพาะของคนที่ login อยู่
func (a *Adapter) ListMyOrders(c *fiber.Ctx) error {
	claims, ok := claimsFrom(c)
	if !ok {
		return WriteError(c, fiber.StatusUnauthorized, "unauthorized", "กรุณาเข้าสู่ระบบ")
	}

	orders, err := a.ports.ServiceLayer.ListMyOrders(c.UserContext(), claims.UserID)
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": orders})
}

// GetMyOrder GET /api/orders/:order_id → 200 {"data": order}
// ไม่มีคำสั่งซื้อเลขนี้ → 400 · มีแต่เป็นของคนอื่น → 403
func (a *Adapter) GetMyOrder(c *fiber.Ctx) error {
	claims, ok := claimsFrom(c)
	if !ok {
		return WriteError(c, fiber.StatusUnauthorized, "unauthorized", "กรุณาเข้าสู่ระบบ")
	}
	id, err := c.ParamsInt("order_id")
	if err != nil || id < 1 {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "order_id ต้องเป็นตัวเลขตั้งแต่ 1 ขึ้นไป")
	}

	order, err := a.ports.ServiceLayer.GetMyOrder(c.UserContext(), claims.UserID, int64(id))
	switch {
	case errors.Is(err, service.ErrOrderNotFound):
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "ไม่พบคำสั่งซื้อเลขนี้")
	case errors.Is(err, service.ErrOrderForbidden):
		return WriteError(c, fiber.StatusForbidden, "forbidden", "คำสั่งซื้อนี้ไม่ใช่ของบัญชีนี้")
	case err != nil:
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": order})
}
