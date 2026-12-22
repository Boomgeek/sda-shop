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
