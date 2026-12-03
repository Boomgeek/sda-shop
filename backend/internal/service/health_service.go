package service

import (
	"context"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// SettingRepository คือสิ่งที่ HealthService ต้องการจากฐานข้อมูล
// ประกาศไว้ฝั่งคนใช้ (service) ไม่ใช่ฝั่งคนทำ (storage)
type SettingRepository interface {
	AppVersion(ctx context.Context) (string, error)
}

// HealthService เช็กว่าระบบพร้อมทำงานหรือยัง
type HealthService struct {
	settings SettingRepository
}

// NewHealthService สร้าง HealthService โดยรับของที่อ่านค่าตั้งค่าได้เข้ามา
func NewHealthService(settings SettingRepository) *HealthService {
	return &HealthService{settings: settings}
}

// Check อ่านเวอร์ชันจากฐานข้อมูล อ่านได้แปลว่าฐานข้อมูลยังต่อได้
func (s *HealthService) Check(ctx context.Context) (domain.Health, error) {
	version, err := s.settings.AppVersion(ctx)
	if err != nil {
		return domain.Health{}, err
	}
	return domain.Health{Status: "ok", AppVersion: version}, nil
}
