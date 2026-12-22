package domain

// CartItem คือสินค้าหนึ่งบรรทัดในตะกร้า
// ชื่อ ราคา และสต็อก อ่านสดจากตาราง products ทุกครั้ง (ต่างจาก OrderItem ที่คัดลอกเก็บไว้)
type CartItem struct {
	ProductID   int64  `json:"product_id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	ImageURL    string `json:"image_url"`
	PriceSatang int64  `json:"price_satang"`
	Quantity    int    `json:"quantity"`
	Stock       int    `json:"stock"`
}

// Subtotal คือราคารวมของบรรทัดนี้ เป็นสตางค์
func (it CartItem) Subtotal() int64 {
	return it.PriceSatang * int64(it.Quantity)
}

// Cart คือตะกร้าทั้งใบที่ตอบให้หน้าเว็บ
type Cart struct {
	Items       []CartItem `json:"items"`
	TotalSatang int64      `json:"total_satang"`
}

// NewCart ประกอบตะกร้าจากรายการสินค้า แล้วรวมยอดให้
// ตะกร้าว่างได้ items เป็น [] (ไม่ใช่ null) และยอด 0
func NewCart(items []CartItem) Cart {
	cart := Cart{Items: []CartItem{}}
	for _, it := range items {
		cart.Items = append(cart.Items, it)
		cart.TotalSatang += it.Subtotal()
	}
	return cart
}
