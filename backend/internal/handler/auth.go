package handler

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
	"github.com/superdev-tech/sda-shop/backend/internal/service"
)

// ตุ่มเรื่องสมัครสมาชิก เข้าสู่ระบบ และโปรไฟล์ของฉัน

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
func (a *Adapter) Register(c *fiber.Ctx) error {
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

	user, err := a.ports.ServiceLayer.Register(c.UserContext(), req.Name, req.Email, req.Password)
	switch {
	case errors.Is(err, service.ErrEmailTaken):
		return WriteError(c, fiber.StatusConflict, "email_taken", "อีเมลนี้มีคนใช้แล้ว")
	case err != nil:
		return internalError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": user})
}

// Login POST /api/auth/login → 200 {"data": {"token": "...", "user": user}}
func (a *Adapter) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "อ่าน body ไม่ได้ ต้องส่งเป็น JSON")
	}
	if strings.TrimSpace(req.Email) == "" || req.Password == "" {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "ต้องกรอก email และ password ให้ครบ")
	}

	token, user, err := a.ports.ServiceLayer.Login(c.UserContext(), req.Email, req.Password)
	switch {
	case errors.Is(err, service.ErrInvalidCredentials):
		return WriteError(c, fiber.StatusUnauthorized, "invalid_credentials", "อีเมลหรือรหัสผ่านไม่ถูกต้อง")
	case err != nil:
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": loginResponse{Token: token, User: user}})
}

// Me GET /api/me → 200 {"data": user} (ต้องผ่าน RequireAuth มาก่อน)
func (a *Adapter) Me(c *fiber.Ctx) error {
	claims, ok := claimsFrom(c)
	if !ok {
		return WriteError(c, fiber.StatusUnauthorized, "unauthorized", "กรุณาเข้าสู่ระบบ")
	}

	user, err := a.ports.ServiceLayer.Me(c.UserContext(), claims.UserID)
	switch {
	case errors.Is(err, service.ErrUserNotFound):
		return WriteError(c, fiber.StatusUnauthorized, "unauthorized", "กรุณาเข้าสู่ระบบ")
	case err != nil:
		return internalError(c, err)
	}
	return c.JSON(fiber.Map{"data": user})
}
