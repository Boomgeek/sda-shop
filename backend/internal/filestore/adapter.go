package filestore

import "net/http"

// ---- ตัวต่อเลโก้ของชั้น filestore ----
// ทุกชั้นเขียนไฟล์นี้แบบเดียวกัน: port → Ports → Adapter → New

// 1. port: สิ่งที่ filestore ต้องใช้จากข้างนอก

// HTTPPort ส่ง HTTP request ได้ (*http.Client ทำได้)
type HTTPPort interface {
	Do(req *http.Request) (*http.Response, error)
}

// 2. Ports: รวมทุก port และค่าตั้งค่าของชั้นนี้ไว้ในที่เดียว
type Ports struct {
	HTTP      HTTPPort
	BaseURL   string // SUPABASE_URL
	SecretKey string // SUPABASE_SECRET_KEY ใช้ที่ backend เท่านั้น
}

// 3. Adapter: ตัวชิ้นเลโก้ของชั้น filestore
type Adapter struct {
	ports Ports
}

// 4. New: ทางเดียวที่จะได้ Adapter ต้องเสียบ Ports มาให้ครบ
func New(ports Ports) *Adapter {
	return &Adapter{ports: ports}
}
