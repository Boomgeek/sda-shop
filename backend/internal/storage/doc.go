// Package storage คุยกับ PostgreSQL ด้วย raw SQL ผ่าน pgx (adapter ฝั่งฐานข้อมูล)
//
// ทั้งชั้นคือตัวต่อเลโก้ 1 ชิ้น: adapter.go มี port → Ports → Adapter → New
// ไฟล์อื่นแยกตามเรื่อง เก็บ public method (ตุ่ม) ที่ service เอาไปเสียบเข้า port ของตัวเอง
package storage
