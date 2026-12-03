package domain

import "time"

// role ของผู้ใช้ ตรงกับ CHECK ในตาราง users
const (
	RoleCustomer = "customer"
	RoleAdmin    = "admin"
)

// User คือผู้ใช้ของร้าน
//
// PasswordHash ติด json:"-" ไว้ จะได้ไม่หลุดออกไปใน response ไม่ว่าส่งออกทางไหน
type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	Role         string    `json:"role"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"-"`
}
