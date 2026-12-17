package handler

import (
	"context"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ---- ตัวต่อเลโก้ของชั้น handler ----
// ทุกชั้นเขียนไฟล์นี้แบบเดียวกัน: port → Ports → Adapter → New
// ส่วนตุ่ม (public method) แยกไว้ตามเรื่องในไฟล์ health.go, auth.go, category.go,
// product.go, cart.go, order.go, upload.go

// 1. port: สิ่งที่ handler ต้องใช้จากชั้น service แยกเป็นเรื่อง ๆ

// HealthPort เช็กสถานะระบบ
type HealthPort interface {
	CheckHealth(ctx context.Context) (domain.Health, error)
}

// AuthPort สมัครสมาชิก เข้าสู่ระบบ และอ่านโปรไฟล์
type AuthPort interface {
	Register(ctx context.Context, name, email, password string) (domain.User, error)
	Login(ctx context.Context, email, password string) (string, domain.User, error)
	Me(ctx context.Context, userID int64) (domain.User, error)
}

// CategoryPort อ่านหมวดหมู่ (เพิ่มในคลิป 5.2)
type CategoryPort interface {
	ListCategories(ctx context.Context) ([]domain.Category, error)
}

// ProductPort อ่านและเพิ่มสินค้า (เพิ่มในคลิป 5.3–5.4 และ 5.9)
type ProductPort interface {
	ListProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int, error)
	ListFeaturedProducts(ctx context.Context) ([]domain.Product, error)
	GetProductBySlug(ctx context.Context, slug string) (domain.Product, error)
	CreateProduct(ctx context.Context, p domain.Product) (domain.Product, error)
}

// CartPort อ่านและแก้ตะกร้าของคนที่ login อยู่ (เพิ่มในคลิป 5.5–5.6)
type CartPort interface {
	GetCart(ctx context.Context, userID int64) (domain.Cart, error)
	AddToCart(ctx context.Context, userID, productID int64, quantity int) (domain.Cart, error)
	UpdateCartItem(ctx context.Context, userID, productID int64, quantity int) (domain.Cart, error)
	RemoveCartItem(ctx context.Context, userID, productID int64) error
}

// OrderPort อ่านและเขียนคำสั่งซื้อ
type OrderPort interface {
	ListAllOrders(ctx context.Context) ([]domain.AdminOrder, error)
	CreateOrder(ctx context.Context, userID int64) (domain.Order, error)
	ListMyOrders(ctx context.Context, userID int64) ([]domain.Order, error)
	GetMyOrder(ctx context.Context, userID, orderID int64) (domain.Order, error)
	UpdateOrderStatus(ctx context.Context, orderID int64, status string) (domain.Order, error)
}

// UploadPort รับรูปไปเก็บแล้วคืน URL (เพิ่มในคลิป 5.10)
type UploadPort interface {
	UploadImage(ctx context.Context, data []byte) (string, error)
}

// ServicePort รวมทุกเรื่องที่ service ทำให้ได้ไว้ในร่องเดียว
type ServicePort interface {
	HealthPort
	AuthPort
	CategoryPort
	ProductPort
	CartPort
	OrderPort
	UploadPort
}

// 2. Ports: รวมทุก port ของชั้นนี้ไว้ในที่เดียว
type Ports struct {
	ServiceLayer ServicePort
}

// 3. Adapter: ตัวชิ้นเลโก้ของชั้น handler
type Adapter struct {
	ports Ports
}

// 4. New: ทางเดียวที่จะได้ Adapter ต้องเสียบ Ports มาให้ครบ
func New(ports Ports) *Adapter {
	return &Adapter{ports: ports}
}
