package handler

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
	"github.com/superdev-tech/sda-shop/backend/internal/service"
)

// ตุ่มเรื่องสินค้า

// ค่า default ของหน้ารายการสินค้า ถ้าหน้าเว็บไม่ส่ง page หรือ limit มา
const (
	defaultPage  = 1
	defaultLimit = 8
	maxLimit     = 50
)

// queryInt อ่าน query string เป็นตัวเลข ไม่ได้ส่งมาใช้ค่า def แทน
func queryInt(c *fiber.Ctx, name string, def int) (int, error) {
	raw := c.Query(name)
	if raw == "" {
		return def, nil
	}
	return strconv.Atoi(raw)
}

// ListProducts GET /api/products?page=&limit=&category=&q=
// → 200 {"data": [...], "meta": {"page", "limit", "total"}}
func (a *Adapter) ListProducts(c *fiber.Ctx) error {
	page, err := queryInt(c, "page", defaultPage)
	if err != nil || page < 1 {
		return WriteError(c, fiber.StatusBadRequest, "invalid_query", "page ต้องเป็นตัวเลขตั้งแต่ 1 ขึ้นไป")
	}
	limit, err := queryInt(c, "limit", defaultLimit)
	if err != nil || limit < 1 {
		return WriteError(c, fiber.StatusBadRequest, "invalid_query", "limit ต้องเป็นตัวเลขตั้งแต่ 1 ขึ้นไป")
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	filter := domain.ProductFilter{
		Page:     page,
		Limit:    limit,
		Category: c.Query("category"),
		Query:    c.Query("q"),
	}
	products, total, err := a.ports.ServiceLayer.ListProducts(c.UserContext(), filter)
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{
		"data": products,
		"meta": fiber.Map{"page": page, "limit": limit, "total": total},
	})
}

// ListFeaturedProducts GET /api/products/featured → 200 {"data": [...]}
func (a *Adapter) ListFeaturedProducts(c *fiber.Ctx) error {
	products, err := a.ports.ServiceLayer.ListFeaturedProducts(c.UserContext())
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": products})
}

// GetProduct GET /api/products/:product_slug → 200 {"data": product}
// ไม่มี slug นี้ → 400 เพราะ 404 สงวนไว้ให้ "ไม่มีเส้น API นี้" เท่านั้น (คลิป 3.8)
func (a *Adapter) GetProduct(c *fiber.Ctx) error {
	product, err := a.ports.ServiceLayer.GetProductBySlug(c.UserContext(), c.Params("product_slug"))
	switch {
	case errors.Is(err, service.ErrProductNotFound):
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "ไม่พบสินค้า slug นี้")
	case err != nil:
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": product})
}
