package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/handler"
)

// ตุ่มของชั้น router

// Mount ผูก route ทั้งหมดเข้ากับ Fiber app ที่ main.go สร้างไว้
//
// เส้นที่ยังไม่ได้เขียน (เช่น GET /api/products/:slug) จะตกไปที่ notFound ตอบ 404
func (a *Adapter) Mount(app *fiber.App) {
	h := a.ports.HandlerLayer
	tokens := a.ports.Tokens

	app.Get("/healthz", h.GetHealth)

	api := app.Group("/api")
	api.Post("/auth/register", h.Register)
	api.Post("/auth/login", h.Login)
	api.Get("/me", RequireAuth(tokens), h.Me)

	admin := api.Group("/admin", RequireAuth(tokens), RequireRole("admin"))
	admin.Get("/orders", h.ListAllOrders)

	app.Use(notFound)
}

// notFound ตอบ 404 ในรูปแบบ error กลาง ให้ทุกเส้นที่ไม่มี (รวมทุกเส้นใต้ /api ที่ยังไม่ได้เขียน)
func notFound(c *fiber.Ctx) error {
	return handler.WriteError(c, fiber.StatusNotFound, "not_found", "ยังไม่มีเส้นนี้: "+c.Method()+" "+c.Path())
}
