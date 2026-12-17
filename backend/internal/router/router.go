package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/handler"
)

// ตุ่มของชั้น router

// Mount ผูก route ทั้งหมดเข้ากับ Fiber app ที่ main.go สร้างไว้
//
// เส้นที่ไม่มีในรายการนี้จะตกไปที่ notFound ตอบ 404
func (a *Adapter) Mount(app *fiber.App) {
	h := a.ports.HandlerLayer
	tokens := a.ports.Tokens

	// ● breakpoint 1 (ไล่ /healthz): หยุดบรรทัดถัดไปตอน server เริ่ม เห็นว่าเส้นถูกผูกกับ handler ตัวไหน
	app.Get("/healthz", h.GetHealth)

	api := app.Group("/api")
	api.Post("/auth/register", h.Register)
	api.Post("/auth/login", h.Login)
	api.Get("/me", RequireAuth(tokens), h.Me)

	// หน้าร้าน (public)
	api.Get("/categories", h.ListCategories)
	api.Get("/products", h.ListProducts)
	// featured ต้องมาก่อน :product_slug ไม่อย่างนั้น Fiber จะจับคำว่า featured เป็น slug
	api.Get("/products/featured", h.ListFeaturedProducts)
	api.Get("/products/:product_slug", h.GetProduct)

	// ตะกร้าและคำสั่งซื้อ (private: ต้อง login)
	cart := api.Group("/cart", RequireAuth(tokens))
	cart.Get("/", h.GetCart)
	cart.Post("/items", h.AddCartItem)
	cart.Patch("/items/:product_id", h.UpdateCartItem)
	cart.Delete("/items/:product_id", h.RemoveCartItem)

	orders := api.Group("/orders", RequireAuth(tokens))
	orders.Post("/", h.CreateOrder)
	orders.Get("/", h.ListMyOrders)
	orders.Get("/:order_id", h.GetMyOrder)

	// หลังร้าน (admin เท่านั้น)
	admin := api.Group("/admin", RequireAuth(tokens), RequireRole("admin"))
	admin.Get("/orders", h.ListAllOrders)
	admin.Patch("/orders/:order_id/status", h.UpdateOrderStatus)
	admin.Post("/products", h.CreateProduct)
	admin.Post("/uploads", h.UploadImage)

	app.Use(notFound)
}

// notFound ตอบ 404 ในรูปแบบ error กลาง ให้ทุกเส้นที่ไม่มี (รวมทุกเส้นใต้ /api ที่ยังไม่ได้เขียน)
func notFound(c *fiber.Ctx) error {
	// ● breakpoint (เส้นที่ไม่มี): ทุกเส้นที่ไม่ได้ผูกไว้มาหยุดที่บรรทัดถัดไปที่เดียว
	return handler.WriteError(c, fiber.StatusNotFound, "not_found", "ยังไม่มีเส้นนี้: "+c.Method()+" "+c.Path())
}
