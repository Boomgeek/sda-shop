// Package router ประกอบ Fiber app: middleware, route และ handler 404 กลาง
package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"github.com/superdev-tech/sda-shop/backend/internal/handler"
	"github.com/superdev-tech/sda-shop/backend/internal/kernel/auth"
)

// HandlerPort คือ handler ที่ router ต้องผูกกับ route (handler.Adapter ทำได้)
// ประกาศไว้ที่นี่เพราะ router เป็นคนใช้
type HandlerPort interface {
	GetHealth(c *fiber.Ctx) error
	Register(c *fiber.Ctx) error
	Login(c *fiber.Ctx) error
	Me(c *fiber.Ctx) error
	ListAllOrders(c *fiber.Ctx) error
}

// TokenVerifier คือสิ่งที่ตรวจ token ได้ (auth.TokenMaker ทำได้)
// ประกาศไว้ที่นี่เพราะ router เป็นคนใช้
type TokenVerifier interface {
	Verify(token string) (auth.Claims, error)
}

// New สร้าง Fiber app แล้วผูก route ทั้งหมด
//
// เส้นที่ยังไม่ได้เขียน (เช่น GET /api/products/:slug) จะตกไปที่ notFound ตอบ 404
func New(frontendOrigin string, h HandlerPort, tokens TokenVerifier) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:               "sda-shop",
		DisableStartupMessage: true,
	})

	app.Use(logger.New())

	// ตั้งค่า CORS แบบแคบไว้ก่อน: อนุญาตเฉพาะ GET/HEAD และ header Accept
	// request ที่ส่ง JSON (Content-Type: application/json), มี Authorization
	// หรือใช้ PATCH/DELETE จะติด CORS preflight ในเบราว์เซอร์
	// ซึ่งเราจะมาแก้กันในคลิป 6.3 (ตอนต่อหน้าเว็บจริง)
	app.Use(cors.New(cors.Config{
		AllowOrigins: frontendOrigin,
		AllowMethods: "GET,HEAD",
		AllowHeaders: "Accept",
	}))

	app.Get("/healthz", h.GetHealth)

	api := app.Group("/api")
	api.Post("/auth/register", h.Register)
	api.Post("/auth/login", h.Login)
	api.Get("/me", RequireAuth(tokens), h.Me)

	admin := api.Group("/admin", RequireAuth(tokens), RequireRole("admin"))
	admin.Get("/orders", h.ListAllOrders)

	app.Use(notFound)

	return app
}

// notFound ตอบ 404 ในรูปแบบ error กลาง ให้ทุกเส้นที่ไม่มี (รวมทุกเส้นใต้ /api ที่ยังไม่ได้เขียน)
func notFound(c *fiber.Ctx) error {
	return handler.WriteError(c, fiber.StatusNotFound, "not_found", "ยังไม่มีเส้นนี้: "+c.Method()+" "+c.Path())
}
