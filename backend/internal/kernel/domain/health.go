package domain

// Health คือสถานะของระบบที่ GET /healthz ตอบกลับ
type Health struct {
	Status     string `json:"status"`
	AppVersion string `json:"app_version"`
}
