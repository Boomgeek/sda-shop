package storage

import (
	"context"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ตุ่มเรื่องตาราง categories

// ListCategories อ่านหมวดหมู่ทั้งหมด เรียงตาม id
func (a *Adapter) ListCategories(ctx context.Context) ([]domain.Category, error) {
	rows, err := a.ports.DB.Query(ctx, `SELECT id, slug, name FROM categories ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []domain.Category{}
	for rows.Next() {
		var c domain.Category
		err := rows.Scan(&c.ID, &c.Slug, &c.Name)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}
