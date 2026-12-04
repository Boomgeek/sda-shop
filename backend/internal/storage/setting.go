package storage

import "context"

// ตุ่มเรื่องตาราง app_settings

// AppVersion อ่านเวอร์ชันของแอปที่เก็บไว้ในฐานข้อมูล
// ถ้าฐานข้อมูลล่มหรือยังไม่ได้รัน migration 002 จะได้ error กลับไป
func (a *Adapter) AppVersion(ctx context.Context) (string, error) {
	var version string
	err := a.ports.DB.QueryRow(ctx, `SELECT value FROM app_settings WHERE key = 'app_version'`).Scan(&version)
	return version, err
}
