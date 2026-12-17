// คำสั่ง seedimages เอารูปสินค้าตัวอย่างขึ้น Supabase Storage แล้วเปลี่ยน image_url ให้ชี้ไปที่นั่น
//
//	make db-seed-images  -> go run ./cmd/seedimages
//
// แยกจาก make db-migrate เพราะต้องมี bucket และ secret key ก่อน ซึ่งเริ่มใช้ในคลิป 5.10
// ยังไม่รันคำสั่งนี้ก็เห็นรูปได้ หน้าเว็บจะใช้ไฟล์ใน frontend/public/images/products
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/config"
	"github.com/superdev-tech/sda-shop/backend/internal/kernel/database"
)

const bucket = "product-images"

func main() {
	dir := flag.String("dir", filepath.Join("..", "frontend", "public", "images", "products"), "โฟลเดอร์รูปสินค้าตัวอย่าง")
	flag.Parse()

	if err := run(*dir); err != nil {
		fmt.Fprintln(os.Stderr, "เอารูปขึ้น Supabase ไม่สำเร็จ:", err)
		os.Exit(1)
	}
}

func run(dir string) error {
	cfg := config.Load() // อ่าน .env ให้ด้วย
	if err := cfg.Validate(); err != nil {
		return err
	}
	baseURL := strings.TrimRight(os.Getenv("SUPABASE_URL"), "/")
	secretKey := os.Getenv("SUPABASE_SECRET_KEY")
	if baseURL == "" || secretKey == "" {
		return errors.New("ยังไม่ได้ใส่ SUPABASE_URL และ SUPABASE_SECRET_KEY ใน .env")
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.jpg"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("ไม่พบรูปใน %s ให้รันจากโฟลเดอร์บนสุดของโปรเจกต์ด้วย make db-seed-images", dir)
	}

	ctx := context.Background()
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// 1. เอารูปขึ้นให้ครบก่อน ถ้าพลาดกลางทาง ลิงก์ในฐานข้อมูลยังเป็นของเดิม
	client := &http.Client{Timeout: 30 * time.Second}
	publicURL := baseURL + "/storage/v1/object/public/" + bucket + "/seed/"
	slugs := make([]string, 0, len(files))
	for _, f := range files {
		slug := strings.TrimSuffix(filepath.Base(f), ".jpg")
		if err := upload(ctx, client, baseURL, secretKey, f); err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(f), err)
		}
		fmt.Println("ขึ้นแล้ว:", slug)
		slugs = append(slugs, slug)
	}
	if err := checkPublic(ctx, client, publicURL+slugs[0]+".jpg"); err != nil {
		return err
	}

	// 2. เปลี่ยนลิงก์ เฉพาะสินค้าที่ยังใช้รูปตัวอย่าง รูปที่ admin เปลี่ยนเองแล้วไม่ถูกทับ
	tag, err := pool.Exec(ctx, `UPDATE products SET image_url = $1 || slug || '.jpg'
		WHERE slug = ANY($2)
		  AND (image_url = '/images/products/' || slug || '.jpg'
		       OR image_url LIKE 'https://%/storage/v1/object/public/product-images/seed/' || slug || '.jpg')`,
		publicURL, slugs)
	if err != nil {
		return fmt.Errorf("เปลี่ยน image_url ไม่ได้: %w", err)
	}
	fmt.Printf("เสร็จแล้ว: รูปขึ้น Supabase %d รูป, สินค้าที่ใช้ลิงก์ Supabase %d ชิ้น\n", len(slugs), tag.RowsAffected())
	return nil
}

// upload ส่งรูปหนึ่งไฟล์ไปที่ seed/<ชื่อไฟล์> ถ้ามีอยู่แล้วให้ทับ จึงรันซ้ำได้
func upload(ctx context.Context, client *http.Client, baseURL, secretKey, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	url := baseURL + "/storage/v1/object/" + bucket + "/seed/" + filepath.Base(file)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("apikey", secretKey)
	req.Header.Set("Content-Type", "image/jpeg")
	req.Header.Set("x-upsert", "true")

	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("ต่อ Supabase ไม่ได้ ตรวจ SUPABASE_URL ใน .env: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusOK {
		return nil
	}

	detail, _ := io.ReadAll(io.LimitReader(res.Body, 500))
	switch {
	case bytes.Contains(detail, []byte("Bucket not found")):
		return fmt.Errorf("ยังไม่มี bucket ชื่อ %s ให้สร้างใน Supabase หน้า Storage ก่อน", bucket)
	case bytes.Contains(detail, []byte("authorization")):
		return errors.New("SUPABASE_SECRET_KEY ไม่ถูก คัดลอกใหม่จาก Settings > API Keys (ขึ้นต้นด้วย sb_secret_)")
	}
	return fmt.Errorf("Supabase ตอบ %d: %s", res.StatusCode, detail)
}

// checkPublic ลองเปิดรูปแบบไม่มี key เหมือนที่เบราว์เซอร์ของลูกค้าทำ
func checkPublic(ctx context.Context, client *http.Client, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("รูปขึ้นแล้วแต่เปิดดูไม่ได้ ให้ตั้ง bucket %s เป็น Public แล้วรันใหม่", bucket)
	}
	return nil
}
