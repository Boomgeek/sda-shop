package storage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ตุ่มเรื่องตาราง products

// productSelect คือ SELECT ที่ทุกตุ่มของสินค้าใช้ร่วมกัน: สินค้า + หมวดของมัน
// ลำดับคอลัมน์ต้องตรงกับ scanProduct
const productSelect = `
	SELECT 
		p.id, p.slug, p.name, p.description, p.price_satang, p.stock, p.image_url, p.is_featured, 
		c.id, c.slug, c.name 
	FROM products p
	JOIN categories c ON c.id = p.category_id`

// scanProduct อ่านหนึ่งแถวของ productSelect ใส่ domain.Product
// รับ pgx.Row ได้ทั้งแถวจาก QueryRow และจาก rows ของ Query
func scanProduct(row pgx.Row) (domain.Product, error) {
	var p domain.Product
	err := row.Scan(&p.ID, &p.Slug, &p.Name, &p.Description, &p.PriceSatang, &p.Stock,
		&p.ImageURL, &p.IsFeatured, &p.Category.ID, &p.Category.Slug, &p.Category.Name)
	return p, err
}

// collectProducts อ่านทุกแถวจาก rows แล้วปิดให้เสมอ ไม่มีแถวเลยได้ slice ว่าง
func collectProducts(rows pgx.Rows) ([]domain.Product, error) {
	defer rows.Close()

	products := []domain.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

// ListProducts อ่านสินค้าหนึ่งหน้าตามตัวกรอง และนับว่าทั้งหมดมีกี่ชิ้น (ไว้ทำ pagination)
//
// ค่าจากผู้ใช้ส่งผ่าน placeholder ($1, $2, …) เสมอ ไม่ต่อเข้าไปใน SQL เอง จึงไม่โดน SQL injection
// ตัวกรองที่ส่งมาเป็นสตริงว่างแปลว่าไม่กรอง เช่น ไม่ส่ง category ก็ได้สินค้าทุกหมวด
func (a *Adapter) ListProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int, error) {
	const where = `
	WHERE ($1 = '' OR c.slug = $1)
	  AND ($2 = '' OR p.name ILIKE '%' || $2 || '%')`
	const order = ` ORDER BY p.id LIMIT $3 OFFSET $4`

	var total int
	err := a.ports.DB.QueryRow(ctx,
		`SELECT count(*) FROM products p JOIN categories c ON c.id = p.category_id`+where,
		f.Category, f.Query,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := a.ports.DB.Query(ctx,
		productSelect+where+order,
		f.Category, f.Query, f.Limit, f.Offset())
	if err != nil {
		return nil, 0, err
	}

	products, err := collectProducts(rows)
	return products, total, err
}

// ListFeaturedProducts อ่านเฉพาะสินค้าแนะนำ (is_featured = true) สำหรับหน้าแรก
func (a *Adapter) ListFeaturedProducts(ctx context.Context) ([]domain.Product, error) {
	const where = ` WHERE p.is_featured = true`
	const order = ` ORDER BY p.id DESC`
	rows, err := a.ports.DB.Query(ctx, productSelect+where+order)
	if err != nil {
		return nil, err
	}

	products, err := collectProducts(rows)
	return products, err
}

// FindProductBySlug หาสินค้าจาก slug ไม่พบคืน domain.ErrNotFound
func (a *Adapter) FindProductBySlug(ctx context.Context, slug string) (domain.Product, error) {
	const where = ` WHERE p.slug = $1`
	p, err := a.findProduct(ctx, where, slug)
	return p, err
}

// FindProductByID หาสินค้าจาก id ไม่พบคืน domain.ErrNotFound
func (a *Adapter) FindProductByID(ctx context.Context, id int64) (domain.Product, error) {
	const where = ` WHERE p.id = $1`
	p, err := a.findProduct(ctx, where, id)
	return p, err
}

func (a *Adapter) findProduct(ctx context.Context, where string, arg any) (domain.Product, error) {
	row := a.ports.DB.QueryRow(ctx, productSelect+where, arg)
	p, err := scanProduct(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Product{}, domain.ErrNotFound
	}
	return p, err
}
