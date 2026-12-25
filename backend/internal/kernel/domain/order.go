package domain

import "time"

// Order คือคำสั่งซื้อหนึ่งใบ เงินเก็บเป็นสตางค์ เช่น 640 บาท = 64000
type Order struct {
	ID          int64       `json:"id"`
	UserID      int64       `json:"-"`
	Status      string      `json:"status"`
	TotalSatang int64       `json:"total_satang"`
	CreatedAt   time.Time   `json:"created_at"`
	Items       []OrderItem `json:"items"`
}

// OrderItem คือสินค้าหนึ่งบรรทัดในคำสั่งซื้อ
// ชื่อและราคาคัดลอกไว้ตอนสั่ง ถ้าร้านเปลี่ยนราคาภายหลัง คำสั่งซื้อเก่าจะไม่เปลี่ยนตาม
type OrderItem struct {
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	PriceSatang int64  `json:"price_satang"`
	Quantity    int    `json:"quantity"`
}

// Customer คือข้อมูลคนสั่งที่หน้าหลังร้านต้องเห็น
type Customer struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// AdminOrder คือคำสั่งซื้อที่หน้าหลังร้านเห็น: Order เดิม + customer บอกว่าใครสั่ง
type AdminOrder struct {
	Order
	Customer Customer `json:"customer"`
}

// สถานะของคำสั่งซื้อ ตรงกับ CHECK ในตาราง orders
// เดินตามลำดับ pending → paid → shipped → completed หรือถูก cancelled
const (
	OrderPending   = "pending"
	OrderPaid      = "paid"
	OrderShipped   = "shipped"
	OrderCompleted = "completed"
	OrderCancelled = "cancelled"
)
