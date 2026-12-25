package storage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ตุ่มเรื่องตาราง orders และ order_items

// ListAllOrders อ่านคำสั่งซื้อของทุกคน ใหม่สุดอยู่บน พร้อมสินค้าและคนสั่ง
//
// ใช้ 2 query: ดึงคำสั่งซื้อทั้งหมดก่อน แล้วดึงสินค้าของทุกใบในครั้งเดียว
// (ไม่ query สินค้าทีละใบ ซึ่งจะกลายเป็นปัญหา N+1 เมื่อคำสั่งซื้อเยอะ)
func (a *Adapter) ListAllOrders(ctx context.Context) ([]domain.AdminOrder, error) {
	rows, err := a.ports.DB.Query(ctx,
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

	itemRows, err := a.ports.DB.Query(ctx,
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

// CreateOrder บันทึกคำสั่งซื้อใน transaction เดียว ทุกขั้นสำเร็จพร้อมกัน หรือไม่เกิดอะไรเลย
//  1. เพิ่มแถวใน orders
//  2. วนทีละสินค้า: ตัดสต็อก แล้วเพิ่มแถวใน order_items
//  3. ล้างตะกร้าของผู้ใช้
//
// ตัดสต็อกด้วย UPDATE … WHERE stock >= จำนวน ถ้าไม่โดนแถวไหนแปลว่ามีคนซื้อตัดหน้าไปแล้ว
// คืน domain.ErrOutOfStock และ Rollback ทุกอย่างที่ทำไปในรอบนี้
func (a *Adapter) CreateOrder(ctx context.Context, o domain.Order) (domain.Order, error) {
	tx, err := a.ports.DB.Begin(ctx)
	if err != nil {
		return domain.Order{}, err
	}
	// ถ้า Commit ไปแล้ว Rollback จะไม่ทำอะไร จึงเขียน defer ไว้ได้เลยตั้งแต่ต้น
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx,
		`INSERT INTO orders (user_id, status, total_satang)
		 VALUES ($1, $2, $3)
		 RETURNING id, created_at`,
		o.UserID, o.Status, o.TotalSatang,
	).Scan(&o.ID, &o.CreatedAt)
	if err != nil {
		return domain.Order{}, err
	}

	for _, it := range o.Items {
		tag, err := tx.Exec(ctx,
			`UPDATE products SET stock = stock - $2, updated_at = now()
			 WHERE id = $1 AND stock >= $2`,
			it.ProductID, it.Quantity)
		if err != nil {
			return domain.Order{}, err
		}
		if tag.RowsAffected() == 0 {
			return domain.Order{}, domain.ErrOutOfStock
		}

		_, err = tx.Exec(ctx,
			`INSERT INTO order_items (order_id, product_id, product_name, price_satang, quantity)
			 VALUES ($1, $2, $3, $4, $5)`,
			o.ID, it.ProductID, it.ProductName, it.PriceSatang, it.Quantity)
		if err != nil {
			return domain.Order{}, err
		}
	}

	if _, err := tx.Exec(ctx, `DELETE FROM cart_items WHERE user_id = $1`, o.UserID); err != nil {
		return domain.Order{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Order{}, err
	}
	return o, nil
}

// ListOrdersByUser อ่านคำสั่งซื้อของผู้ใช้หนึ่งคน ใหม่สุดอยู่บน พร้อมสินค้าในแต่ละใบ
func (a *Adapter) ListOrdersByUser(ctx context.Context, userID int64) ([]domain.Order, error) {
	rows, err := a.ports.DB.Query(ctx,
		`SELECT id, user_id, status, total_satang, created_at
		 FROM orders
		 WHERE user_id = $1
		 ORDER BY created_at DESC, id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []domain.Order{}
	var ids []int64
	for rows.Next() {
		var o domain.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalSatang, &o.CreatedAt); err != nil {
			return nil, err
		}
		ids = append(ids, o.ID)
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	items, err := a.listOrderItems(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range orders {
		oId := orders[i].ID
		orders[i].Items = items[oId]
	}
	return orders, nil
}

// listOrderItems อ่านสินค้าของหลายคำสั่งซื้อใน query เดียว (เลี่ยงปัญหา N+1)
// คืน map จาก order id → สินค้าของใบนั้น ทุกใบที่ขอได้ slice เสมอ แม้จะว่าง
func (a *Adapter) listOrderItems(ctx context.Context, orderIDs []int64) (map[int64][]domain.OrderItem, error) {
	items := map[int64][]domain.OrderItem{}
	for _, id := range orderIDs {
		items[id] = []domain.OrderItem{}
	}
	if len(orderIDs) == 0 {
		return items, nil
	}

	rows, err := a.ports.DB.Query(ctx,
		`SELECT order_id, product_id, product_name, price_satang, quantity
		 FROM order_items
		 WHERE order_id = ANY($1)
		 ORDER BY id`, orderIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var orderID int64
		var it domain.OrderItem
		if err := rows.Scan(&orderID, &it.ProductID, &it.ProductName, &it.PriceSatang, &it.Quantity); err != nil {
			return nil, err
		}
		items[orderID] = append(items[orderID], it)
	}
	return items, rows.Err()
}

// FindOrderByID หาคำสั่งซื้อจาก id พร้อมสินค้า ไม่พบคืน domain.ErrNotFound
// ไม่ได้เช็กว่าเป็นของใคร (service เป็นคนเช็ก เพราะเป็นกฎของร้าน ไม่ใช่เรื่องของ SQL)
func (a *Adapter) FindOrderByID(ctx context.Context, id int64) (domain.Order, error) {
	var o domain.Order
	err := a.ports.DB.QueryRow(ctx,
		`SELECT id, user_id, status, total_satang, created_at FROM orders WHERE id = $1`, id,
	).Scan(&o.ID, &o.UserID, &o.Status, &o.TotalSatang, &o.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Order{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Order{}, err
	}
	return a.withItems(ctx, o)
}

// withItems เติมสินค้าให้คำสั่งซื้อใบเดียว
func (a *Adapter) withItems(ctx context.Context, o domain.Order) (domain.Order, error) {
	items, err := a.listOrderItems(ctx, []int64{o.ID})
	if err != nil {
		return domain.Order{}, err
	}
	o.Items = items[o.ID]
	return o, nil
}
