// Package router ผูก route ทั้งหมดของร้านเข้ากับ Fiber app ที่ main.go สร้างไว้
//
// ทั้งชั้นคือตัวต่อเลโก้ 1 ชิ้น: adapter.go มี port → Ports → Adapter → New
// router.go เก็บตุ่ม Mount ที่ผูก route · middleware.go เก็บด่านตรวจ token และ CORS
package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/auth"
)

// ---- ตัวต่อเลโก้ของชั้น router ----
// ทุกชั้นเขียนไฟล์นี้แบบเดียวกัน: port → Ports → Adapter → New

// 1. port: สิ่งที่ router ต้องใช้จากข้างนอก
// router เป็นคนเรียก จึงเป็นคนกำหนดหน้าตาของ port

// HandlerPort คือ handler ที่ router ต้องผูกกับ route (handler.Adapter ทำได้)
// ทุกเส้นใน Mount ต้องมีตุ่มที่นี่ (เส้นใหม่ = เพิ่ม method ที่นี่ 1 บรรทัด)
type HandlerPort interface {
	GetHealth(c *fiber.Ctx) error

	// สมาชิก (มีให้ตั้งแต่ start-m5)
	Register(c *fiber.Ctx) error
	Login(c *fiber.Ctx) error
	Me(c *fiber.Ctx) error

	// หน้าร้าน (คลิป 5.2–5.4)
	ListCategories(c *fiber.Ctx) error
	ListProducts(c *fiber.Ctx) error
	ListFeaturedProducts(c *fiber.Ctx) error
	GetProduct(c *fiber.Ctx) error

	// ตะกร้า (คลิป 5.5–5.6)
	GetCart(c *fiber.Ctx) error
	AddCartItem(c *fiber.Ctx) error
	UpdateCartItem(c *fiber.Ctx) error
	RemoveCartItem(c *fiber.Ctx) error

	// คำสั่งซื้อ (คลิป 5.7–5.8)
	CreateOrder(c *fiber.Ctx) error
	ListMyOrders(c *fiber.Ctx) error
	GetMyOrder(c *fiber.Ctx) error

	// หลังร้าน (15 มีให้ตั้งแต่ start-m5 · 16–17 คลิป 5.9)
	ListAllOrders(c *fiber.Ctx) error
	UpdateOrderStatus(c *fiber.Ctx) error
	CreateProduct(c *fiber.Ctx) error

	// อัปโหลดรูป (คลิป 5.10)
	UploadImage(c *fiber.Ctx) error
}

// TokenPort ตรวจ token ได้ (auth.TokenMaker จาก kernel ทำได้)
type TokenPort interface {
	Verify(token string) (auth.Claims, error)
}

// 2. Ports: รวมทุก port ของชั้นนี้ไว้ในที่เดียว
type Ports struct {
	HandlerLayer HandlerPort
	Tokens       TokenPort
}

// 3. Adapter: ตัวชิ้นเลโก้ของชั้น router
type Adapter struct {
	ports Ports
}

// 4. New: ทางเดียวที่จะได้ Adapter ต้องเสียบ Ports มาให้ครบ
func New(ports Ports) *Adapter {
	return &Adapter{ports: ports}
}
