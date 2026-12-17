package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
)

// maxImageBytes ขนาดรูปใหญ่สุดที่รับ: 2 MB
const maxImageBytes = 2 * 1024 * 1024

// imageExt ชนิดรูปที่รับ คู่กับนามสกุลไฟล์ที่จะใช้เก็บ
var imageExt = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// error ที่ handler ต้องแปลงเป็น HTTP status
var (
	// ErrImageTooLarge รูปใหญ่เกินที่รับ
	ErrImageTooLarge = errors.New("รูปใหญ่เกิน 2 MB")
	// ErrImageType ไม่ใช่ชนิดรูปที่รับ
	ErrImageType = errors.New("รับเฉพาะ JPG, PNG และ WebP")
)

// ตุ่มเรื่องอัปโหลด

// UploadImage ตรวจรูป ตั้งชื่อใหม่ แล้วส่งไปเก็บ คืน URL ของรูป
func (a *Adapter) UploadImage(ctx context.Context, data []byte) (string, error) {
	if len(data) > maxImageBytes {
		return "", ErrImageTooLarge
	}

	// ดูชนิดจากเนื้อไฟล์จริง เพราะชื่อไฟล์และ Content-Type ที่ส่งมาปลอมได้
	contentType := http.DetectContentType(data)
	ext, ok := imageExt[contentType]
	if !ok {
		return "", ErrImageType
	}

	// ตั้งชื่อแบบสุ่ม ชื่อจึงไม่ซ้ำกัน และไม่ต้องใช้ชื่อไฟล์ที่ผู้ใช้ส่งมา
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return "", err
	}
	return a.ports.Files.SaveImage(ctx, hex.EncodeToString(id)+ext, contentType, data)
}
