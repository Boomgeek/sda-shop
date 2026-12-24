package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/superdev-tech/sda-shop/backend/internal/service"
)

// ตุ่มเรื่องตะกร้า (ทุกเส้นต้องผ่าน RequireAuth มาก่อน)
type addCartItemRequest struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

// updateCartItemRequest ใช้ pointer เพื่อแยก "ไม่ได้ส่ง quantity มา" (nil) ออกจาก "ส่ง 0 มา"
type updateCartItemRequest struct {
	Quantity *int `json:"quantity"`
}

// cartError แปลง error ของเรื่องตะกร้าเป็น HTTP status ใช้ร่วมกันหลายตุ่ม
// id ที่ส่งมาแต่ไม่มีอยู่จริงนับเป็นข้อมูลที่ใช้ไม่ได้ → 400 (404 ใช้กับเส้นที่ไม่มีเท่านั้น)
func cartError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrProductNotFound):
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "ไม่พบสินค้า id นี้")
	case errors.Is(err, service.ErrOutOfStock):
		return WriteError(c, fiber.StatusConflict, "out_of_stock", "สินค้าในสต็อกไม่พอ")
	case errors.Is(err, service.ErrCartItemNotFound):
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "ไม่มีสินค้านี้ในตะกร้า")
	default:
		return internalError(c, err)
	}
}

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

// AddCartItem POST /api/cart/items → 201 {"data": cart}
func (a *Adapter) AddCartItem(c *fiber.Ctx) error {
	claims, ok := claimsFrom(c)
	if !ok {
		return WriteError(c, fiber.StatusUnauthorized, "unauthorized", "กรุณาเข้าสู่ระบบ")
	}
	var req addCartItemRequest
	if err := c.BodyParser(&req); err != nil {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "อ่าน body ไม่ได้ ต้องส่งเป็น JSON")
	}
	if req.ProductID < 1 || req.Quantity < 1 {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "ต้องส่ง product_id และ quantity ตั้งแต่ 1 ขึ้นไป")
	}

	cart, err := a.ports.ServiceLayer.AddToCart(c.UserContext(), claims.UserID, req.ProductID, req.Quantity)
	if err != nil {
		return cartError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": cart})
}

// UpdateCartItem PATCH /api/cart/items/:product_id → 200 {"data": cart}
func (a *Adapter) UpdateCartItem(c *fiber.Ctx) error {
	claims, ok := claimsFrom(c)
	if !ok {
		return WriteError(c, fiber.StatusUnauthorized, "unauthorized", "กรุณาเข้าสู่ระบบ")
	}

	productID, err := c.ParamsInt("product_id")
	if err != nil || productID < 1 {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "product_id ต้องเป็นตัวเลข")
	}
	var req updateCartItemRequest
	if err := c.BodyParser(&req); err != nil {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "อ่าน body ไม่ได้ ต้องส่งเป็น JSON")
	}
	if req.Quantity == nil {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "ต้องส่ง quantity")
	}
	if *req.Quantity < 1 {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "quantity ต้องตั้งแต่ 1 ขึ้นไป ถ้าจะเอาออกให้ใช้ DELETE")
	}

	cart, err := a.ports.ServiceLayer.UpdateCartItem(c.UserContext(), claims.UserID, int64(productID), *req.Quantity)
	if err != nil {
		return cartError(c, err)
	}
	return c.JSON(fiber.Map{"data": cart})
}

// RemoveCartItem DELETE /api/cart/items/:product_id → 204 ไม่มี body
func (a *Adapter) RemoveCartItem(c *fiber.Ctx) error {
	claims, ok := claimsFrom(c)
	if !ok {
		return WriteError(c, fiber.StatusUnauthorized, "unauthorized", "กรุณาเข้าสู่ระบบ")
	}
	productID, err := c.ParamsInt("product_id")
	if err != nil || productID < 1 {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "product_id ต้องเป็นตัวเลข")
	}

	cart, err := a.ports.ServiceLayer.RemoveCartItem(c.UserContext(), claims.UserID, int64(productID))
	if err != nil {
		return cartError(c, err)
	}
	return c.JSON(fiber.Map{"data": cart})
}
