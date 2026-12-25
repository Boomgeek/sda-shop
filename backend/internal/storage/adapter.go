package storage

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ---- ตัวต่อเลโก้ของชั้น storage ----
// ทุกชั้นเขียนไฟล์นี้แบบเดียวกัน: port → Ports → Adapter → New
// ส่วนตุ่ม (public method) แยกไว้ตามเรื่องในไฟล์ setting.go, user.go, order.go

// 1. port: สิ่งที่ storage ต้องใช้จากข้างนอก คือฐานข้อมูลที่รับ SQL ได้
// *pgxpool.Pool จาก kernel/database มีเมธอดครบ จึงเสียบได้เลย
type DBPort interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	// Begin เปิด transaction ให้หลายคำสั่งสำเร็จพร้อมกันหรือไม่เกิดเลย
	Begin(ctx context.Context) (pgx.Tx, error)
}

// 2. Ports: รวมทุก port ของชั้นนี้ไว้ในที่เดียว
type Ports struct {
	DB DBPort
}

// 3. Adapter: ตัวชิ้นเลโก้ของชั้น storage
type Adapter struct {
	ports Ports
}

// 4. New: ทางเดียวที่จะได้ Adapter ต้องเสียบ Ports มาให้ครบ
func New(ports Ports) *Adapter {
	return &Adapter{ports: ports}
}
