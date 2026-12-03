package handler

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
	"github.com/superdev-tech/sda-shop/backend/internal/service"
)

// AuthService คือสิ่งที่ AuthHandler ต้องการจากชั้น service
type AuthService interface {
	Register(ctx context.Context, name, email, password string) (domain.User, error)
	Login(ctx context.Context, email, password string) (string, domain.User, error)
	Me(ctx context.Context, userID int64) (domain.User, error)
}

// AuthHandler ตอบเส้นสมัครสมาชิก เข้าสู่ระบบ และโปรไฟล์ของฉัน
type AuthHandler struct {
	svc AuthService
}

// NewAuthHandler สร้าง AuthHandler
func NewAuthHandler(svc AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
}

// minPasswordLength คือความยาวรหัสผ่านขั้นต่ำตอนสมัคร
const minPasswordLength = 8

// Register POST /api/auth/register → 201 {"data": user}
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "อ่าน body ไม่ได้ ต้องส่งเป็น JSON")
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Email) == "" || req.Password == "" {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "ต้องกรอก name, email และ password ให้ครบ")
	}
	if utf8.RuneCountInString(req.Password) < minPasswordLength {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "password ต้องยาวอย่างน้อย 8 ตัวอักษร")
	}

	user, err := h.svc.Register(c.UserContext(), req.Name, req.Email, req.Password)
	switch {
	case errors.Is(err, service.ErrEmailTaken):
		return WriteError(c, fiber.StatusConflict, "email_taken", "อีเมลนี้มีคนใช้แล้ว")
	case err != nil:
		return internalError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": user})
}

// Login POST /api/auth/login → 200 {"data": {"token": "...", "user": user}}
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "อ่าน body ไม่ได้ ต้องส่งเป็น JSON")
	}
	if strings.TrimSpace(req.Email) == "" || req.Password == "" {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "ต้องกรอก email และ password ให้ครบ")
	}

	token, user, err := h.svc.Login(c.UserContext(), req.Email, req.Password)
	switch {
	case errors.Is(err, service.ErrInvalidCredentials):
		return WriteError(c, fiber.StatusUnauthorized, "invalid_credentials", "อีเมลหรือรหัสผ่านไม่ถูกต้อง")
	case err != nil:
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": loginResponse{Token: token, User: user}})
}

// Me GET /api/me → 200 {"data": user} (ต้องผ่าน RequireAuth มาก่อน)
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	claims, ok := claimsFrom(c)
	if !ok {
		return WriteError(c, fiber.StatusUnauthorized, "unauthorized", "กรุณาเข้าสู่ระบบ")
	}

	user, err := h.svc.Me(c.UserContext(), claims.UserID)
	switch {
	case errors.Is(err, service.ErrUserNotFound):
		return WriteError(c, fiber.StatusUnauthorized, "unauthorized", "กรุณาเข้าสู่ระบบ")
	case err != nil:
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": user})
}
