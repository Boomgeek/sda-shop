// Package domain เก็บ entity และกฎทางธุรกิจของร้าน เช่น User, Order
// ไม่ขึ้นกับ Fiber หรือฐานข้อมูล (ชั้นในสุดของ Clean / Hexagonal Architecture)
// อยู่ใน kernel เพราะทุกชั้น (handler, service, storage) ใช้ร่วมกัน
package domain
