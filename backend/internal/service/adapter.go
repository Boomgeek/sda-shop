package service

import (
	"context"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ---- ตัวต่อเลโก้ของชั้น service ----
// ทุกชั้นเขียนไฟล์นี้แบบเดียวกัน: port → Ports → Adapter → New
// ส่วนตุ่ม (public method) แยกไว้ตามเรื่องในไฟล์ health.go, auth.go, category.go,
// product.go, cart.go, order.go, upload.go

// 1. port: สิ่งที่ service ต้องใช้จากข้างนอก แยกเป็นเรื่อง ๆ
// service เป็นคนเรียก จึงเป็นคนกำหนดหน้าตาของ port (ไม่ใช่ storage)

// SettingPort อ่านค่าตั้งค่าของร้าน
type SettingPort interface {
	AppVersion(ctx context.Context) (string, error)
}

// UserPort อ่านและเขียนข้อมูลผู้ใช้
type UserPort interface {
	CreateUser(ctx context.Context, u domain.User) (domain.User, error)
	FindUserByEmail(ctx context.Context, email string) (domain.User, error)
	FindUserByID(ctx context.Context, id int64) (domain.User, error)
}

// CategoryPort อ่านหมวดหมู่ (เพิ่มในคลิป 5.2)
type CategoryPort interface {
	ListCategories(ctx context.Context) ([]domain.Category, error)
}

// ProductPort อ่านและเพิ่มสินค้า (เพิ่มในคลิป 5.3–5.4 และ 5.9)
type ProductPort interface {
	ListProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int, error)
	ListFeaturedProducts(ctx context.Context) ([]domain.Product, error)
	FindProductBySlug(ctx context.Context, slug string) (domain.Product, error)
	FindProductByID(ctx context.Context, id int64) (domain.Product, error)
	CreateProduct(ctx context.Context, p domain.Product) (domain.Product, error)
}

// CartPort อ่านและแก้ตะกร้า (เพิ่มในคลิป 5.5–5.6)
type CartPort interface {
	ListCartItems(ctx context.Context, userID int64) ([]domain.CartItem, error)
	AddCartItem(ctx context.Context, userID, productID int64, quantity int) error
	UpdateCartItem(ctx context.Context, userID, productID int64, quantity int) error
	RemoveCartItem(ctx context.Context, userID, productID int64) error
}

// OrderPort อ่านและเขียนคำสั่งซื้อ
type OrderPort interface {
	ListAllOrders(ctx context.Context) ([]domain.AdminOrder, error)
	CreateOrder(ctx context.Context, o domain.Order) (domain.Order, error)
	ListOrdersByUser(ctx context.Context, userID int64) ([]domain.Order, error)
	FindOrderByID(ctx context.Context, id int64) (domain.Order, error)
	UpdateOrderStatus(ctx context.Context, id int64, status string) (domain.Order, error)
}

// TokenPort ออก token ให้ผู้ใช้ที่ login ผ่าน (auth.TokenMaker จาก kernel ทำได้)
type TokenPort interface {
	Issue(userID int64, role string) (string, error)
}

// FilePort เก็บไฟล์รูปแล้วคืน URL (filestore.Adapter ทำได้ เพิ่มในคลิป 5.10)
type FilePort interface {
	SaveImage(ctx context.Context, name, contentType string, data []byte) (string, error)
}

// StoragePort รวมทุกเรื่องที่ storage ทำให้ได้ไว้ในร่องเดียว
type StoragePort interface {
	SettingPort
	UserPort
	CategoryPort
	ProductPort
	CartPort
	OrderPort
}

// 2. Ports: รวมทุก port ของชั้นนี้ไว้ในที่เดียว
type Ports struct {
	StorageLayer StoragePort
	Tokens       TokenPort
	Files        FilePort
}

// 3. Adapter: ตัวชิ้นเลโก้ของชั้น service
type Adapter struct {
	ports Ports
}

// 4. New: ทางเดียวที่จะได้ Adapter ต้องเสียบ Ports มาให้ครบ
func New(ports Ports) *Adapter {
	return &Adapter{ports: ports}
}
