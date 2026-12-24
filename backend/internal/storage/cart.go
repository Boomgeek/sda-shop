package storage

import (
	"context"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ตุ่มเรื่องตาราง cart_items (หนึ่งแถว = สินค้าหนึ่งชนิดในตะกร้าของผู้ใช้หนึ่งคน)

// ListCartItems อ่านสินค้าในตะกร้าของผู้ใช้ พร้อมชื่อ ราคา และสต็อกล่าสุดจาก products
func (a *Adapter) ListCartItems(ctx context.Context, userID int64) ([]domain.CartItem, error) {
	rows, err := a.ports.DB.Query(ctx,
		`SELECT p.id, p.slug, p.name, p.image_url, p.price_satang, ci.quantity, p.stock
		 FROM cart_items ci
		 JOIN products p ON p.id = ci.product_id
		 WHERE ci.user_id = $1
		 ORDER BY ci.created_at, p.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []domain.CartItem{}
	for rows.Next() {
		var it domain.CartItem
		if err := rows.Scan(&it.ProductID, &it.Slug, &it.Name, &it.ImageURL,
			&it.PriceSatang, &it.Quantity, &it.Stock); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// AddCartItem ใส่สินค้าลงตะกร้าแบบ upsert:
// ยังไม่มีแถวนี้ก็ INSERT ถ้ามีแล้ว (ชน PRIMARY KEY user_id + product_id) ก็บวกจำนวนเพิ่ม
func (a *Adapter) AddCartItem(ctx context.Context, userID, productID int64, quantity int) error {
	_, err := a.ports.DB.Exec(ctx,
		`INSERT INTO cart_items (user_id, product_id, quantity)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (user_id, product_id)
		 DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity`,
		userID, productID, quantity)
	return err
}

// UpdateCartItem เปลี่ยนจำนวนของสินค้าที่อยู่ในตะกร้าแล้ว ไม่มีแถวนี้คืน domain.ErrNotFound
func (a *Adapter) UpdateCartItem(ctx context.Context, userID, productID int64, quantity int) error {
	tag, err := a.ports.DB.Exec(ctx,
		`UPDATE cart_items SET quantity = $3 WHERE user_id = $1 AND product_id = $2`,
		userID, productID, quantity)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// RemoveCartItem เอาสินค้าออกจากตะกร้า ไม่มีแถวนี้คืน domain.ErrNotFound
func (a *Adapter) RemoveCartItem(ctx context.Context, userID, productID int64) error {
	tag, err := a.ports.DB.Exec(ctx,
		`DELETE FROM cart_items WHERE user_id = $1 AND product_id = $2`,
		userID, productID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
