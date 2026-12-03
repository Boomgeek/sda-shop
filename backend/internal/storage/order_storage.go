package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// OrderStorage อ่านตาราง orders และ order_items
type OrderStorage struct {
	db *pgxpool.Pool
}

// NewOrderStorage สร้าง OrderStorage จาก connection pool
func NewOrderStorage(db *pgxpool.Pool) *OrderStorage {
	return &OrderStorage{db: db}
}

// ListAll อ่านคำสั่งซื้อของทุกคน ใหม่สุดอยู่บน พร้อมสินค้าและคนสั่ง
//
// ใช้ 2 query: ดึงคำสั่งซื้อทั้งหมดก่อน แล้วดึงสินค้าของทุกใบในครั้งเดียว
// (ไม่ query สินค้าทีละใบ ซึ่งจะกลายเป็นปัญหา N+1 เมื่อคำสั่งซื้อเยอะ)
func (s *OrderStorage) ListAll(ctx context.Context) ([]domain.AdminOrder, error) {
	rows, err := s.db.Query(ctx,
		`SELECT o.id, o.user_id, o.status, o.total_satang, o.created_at,
		        u.id, u.name, u.email
		 FROM orders o
		 JOIN users u ON u.id = o.user_id
		 ORDER BY o.created_at DESC, o.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []domain.AdminOrder{}
	index := map[int64]int{} // order id → ตำแหน่งใน orders
	var ids []int64
	for rows.Next() {
		var o domain.AdminOrder
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalSatang, &o.CreatedAt,
			&o.Customer.ID, &o.Customer.Name, &o.Customer.Email); err != nil {
			return nil, err
		}
		o.Items = []domain.OrderItem{}
		index[o.ID] = len(orders)
		ids = append(ids, o.ID)
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return orders, nil
	}

	itemRows, err := s.db.Query(ctx,
		`SELECT order_id, product_id, product_name, price_satang, quantity
		 FROM order_items
		 WHERE order_id = ANY($1)
		 ORDER BY id`, ids)
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()

	for itemRows.Next() {
		var orderID int64
		var it domain.OrderItem
		if err := itemRows.Scan(&orderID, &it.ProductID, &it.ProductName, &it.PriceSatang, &it.Quantity); err != nil {
			return nil, err
		}
		i := index[orderID]
		orders[i].Items = append(orders[i].Items, it)
	}
	return orders, itemRows.Err()
}
