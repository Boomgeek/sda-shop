package filestore

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// bucket คือที่เก็บรูปสินค้าใน Supabase Storage ต้องสร้างไว้ก่อนและตั้งเป็น public
const bucket = "product-images"

// ตุ่มเรื่องรูปภาพ

// SaveImage ส่งรูปขึ้น Supabase Storage แล้วคืน URL ที่เปิดดูรูปได้
func (a *Adapter) SaveImage(ctx context.Context, name, contentType string, data []byte) (string, error) {
	if a.ports.BaseURL == "" || a.ports.SecretKey == "" {
		return "", domain.ErrNotConfigured
	}
	base := strings.TrimRight(a.ports.BaseURL, "/") + "/storage/v1/object/"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+bucket+"/"+name, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("apikey", a.ports.SecretKey)
	req.Header.Set("Content-Type", contentType)

	res, err := a.ports.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("ต่อ Supabase Storage ไม่ได้: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(res.Body, 500))
		return "", fmt.Errorf("Supabase Storage ตอบ %d: %s", res.StatusCode, detail)
	}
	return base + "public/" + bucket + "/" + name, nil
}
