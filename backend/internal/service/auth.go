package service

import (
	"context"
	"errors"
	"strings"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/auth"
	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// error ที่ handler ต้องแปลงเป็น HTTP status
var (
	// ErrEmailTaken อีเมลนี้มีคนสมัครแล้ว
	ErrEmailTaken = errors.New("อีเมลนี้มีคนใช้แล้ว")
	// ErrInvalidCredentials อีเมลหรือรหัสผ่านผิด (ไม่บอกว่าผิดที่ช่องไหน)
	ErrInvalidCredentials = errors.New("อีเมลหรือรหัสผ่านไม่ถูกต้อง")
	// ErrUserNotFound ไม่พบผู้ใช้ตาม id ใน token เช่น บัญชีถูกลบไปแล้ว
	ErrUserNotFound = errors.New("ไม่พบผู้ใช้")
)

// ตุ่มเรื่องสมัครสมาชิก เข้าสู่ระบบ และโปรไฟล์ของตัวเอง

// Register สร้างบัญชีลูกค้าใหม่ เก็บรหัสผ่านเป็น bcrypt hash
// ทุกคนที่สมัครเองได้ role customer เสมอ (admin มาจาก seed เท่านั้น)
func (a *Adapter) Register(ctx context.Context, name, email, password string) (domain.User, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return domain.User{}, err
	}
	user, err := a.ports.StorageLayer.CreateUser(ctx, domain.User{
		Name:         strings.TrimSpace(name),
		Email:        normalizeEmail(email),
		PasswordHash: hash,
		Role:         domain.RoleCustomer,
	})
	if errors.Is(err, domain.ErrAlreadyExists) {
		return domain.User{}, ErrEmailTaken
	}
	return user, err
}

// Login ตรวจอีเมลและรหัสผ่าน ถ้าถูกต้องออก token ให้
// ไม่พบอีเมล กับรหัสผิด ตอบ ErrInvalidCredentials เหมือนกัน
func (a *Adapter) Login(ctx context.Context, email, password string) (string, domain.User, error) {
	user, err := a.ports.StorageLayer.FindUserByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, domain.ErrNotFound) {
		return "", domain.User{}, ErrInvalidCredentials
	}
	if err != nil {
		return "", domain.User{}, err
	}
	if !auth.CheckPassword(user.PasswordHash, password) {
		return "", domain.User{}, ErrInvalidCredentials
	}
	token, err := a.ports.Tokens.Issue(user.ID, user.Role)
	if err != nil {
		return "", domain.User{}, err
	}
	return token, user, nil
}

// Me อ่านข้อมูลของผู้ใช้ที่ login อยู่ จาก id ที่อยู่ใน token
func (a *Adapter) Me(ctx context.Context, userID int64) (domain.User, error) {
	user, err := a.ports.StorageLayer.FindUserByID(ctx, userID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, ErrUserNotFound
	}
	return user, err
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
