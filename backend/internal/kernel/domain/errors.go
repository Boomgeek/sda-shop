package domain

import "errors"

// error กลางที่ storage ใช้บอก service ว่าเกิดอะไรขึ้น โดย service ไม่ต้องรู้จัก pgx
var (
	// ErrNotFound ไม่พบข้อมูลที่หา
	ErrNotFound = errors.New("not found")
	// ErrAlreadyExists ข้อมูลซ้ำกับที่มีอยู่แล้ว (ชน UNIQUE)
	ErrAlreadyExists = errors.New("already exists")
	// ErrOutOfStock สต็อกไม่พอตอนตัดสต็อก (เช่น มีคนซื้อตัดหน้าไปก่อน)
	ErrOutOfStock = errors.New("out of stock")
	// ErrNotConfigured ยังไม่ได้ตั้งค่าที่จำเป็นใน .env
	ErrNotConfigured = errors.New("not configured")
)
