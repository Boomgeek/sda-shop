package domain

// Product คือสินค้าหนึ่งชิ้น ราคาเก็บเป็นสตางค์ เช่น 320 บาท = 32000
// ตอบออกไปพร้อมหมวดของตัวเอง ให้หน้าเว็บไม่ต้องเรียกเส้นหมวดซ้ำ
type Product struct {
	ID          int64    `json:"id"`
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	PriceSatang int64    `json:"price_satang"`
	Stock       int      `json:"stock"`
	ImageURL    string   `json:"image_url"`
	IsFeatured  bool     `json:"is_featured"`
	Category    Category `json:"category"`
}

// ProductFilter คือเงื่อนไขของหน้ารายการสินค้า มาจาก query string
// Category กับ Query เป็นค่าว่างได้ แปลว่าไม่กรอง
type ProductFilter struct {
	Page     int
	Limit    int
	Category string
	Query    string
}

// Offset บอกว่าต้องข้ามกี่แถวก่อนเริ่มหน้านี้ เช่น หน้า 3 ละ 8 ชิ้น ข้าม 16 แถว
func (f ProductFilter) Offset() int {
	return (f.Page - 1) * f.Limit
}
