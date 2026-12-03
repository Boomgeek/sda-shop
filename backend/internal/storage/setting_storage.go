package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SettingStorage อ่านค่าตั้งค่าของร้านจากตาราง app_settings
type SettingStorage struct {
	db *pgxpool.Pool
}

// NewSettingStorage สร้าง SettingStorage จาก connection pool
func NewSettingStorage(db *pgxpool.Pool) *SettingStorage {
	return &SettingStorage{db: db}
}

// AppVersion อ่านเวอร์ชันของแอปที่เก็บไว้ในฐานข้อมูล
// ถ้าฐานข้อมูลล่มหรือยังไม่ได้รัน migration 002 จะได้ error กลับไป
func (s *SettingStorage) AppVersion(ctx context.Context) (string, error) {
	var version string
	err := s.db.QueryRow(ctx, `SELECT value FROM app_settings WHERE key = 'app_version'`).Scan(&version)
	return version, err
}
