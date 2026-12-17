package handler

import (
	"errors"
	"io"

	"github.com/gofiber/fiber/v2"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
	"github.com/superdev-tech/sda-shop/backend/internal/service"
)

// ตุ่มเรื่องอัปโหลด

// UploadImage POST /api/admin/uploads → 201 {"data": {"url": "..."}} (admin เท่านั้น)
// เส้นนี้รับเป็น multipart/form-data ไม่ใช่ JSON ตัวไฟล์อยู่ในช่องชื่อ file
func (a *Adapter) UploadImage(c *fiber.Ctx) error {
	header, err := c.FormFile("file")
	if err != nil {
		return WriteError(c, fiber.StatusBadRequest, "validation_error", "ต้องแนบรูปในช่อง file")
	}
	file, err := header.Open()
	if err != nil {
		return internalError(c, err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return internalError(c, err)
	}

	url, err := a.ports.ServiceLayer.UploadImage(c.UserContext(), data)
	switch {
	case errors.Is(err, service.ErrImageTooLarge), errors.Is(err, service.ErrImageType):
		return WriteError(c, fiber.StatusBadRequest, "validation_error", err.Error())
	case errors.Is(err, domain.ErrNotConfigured):
		return WriteError(c, fiber.StatusServiceUnavailable, "upload_not_ready", "ยังไม่ได้ตั้งค่า SUPABASE_URL และ SUPABASE_SECRET_KEY ใน .env")
	case err != nil:
		return internalError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": fiber.Map{"url": url}})
}
