package service

import (
	"context"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ตุ่มเรื่องตะกร้า (ทุกตุ่มรับ userID จาก token ตะกร้าจึงเป็นของคนที่ login อยู่เสมอ)

// GetCart คืนตะกร้าของผู้ใช้พร้อมยอดรวม
func (a *Adapter) GetCart(ctx context.Context, userID int64) (domain.Cart, error) {
	items, err := a.ports.StorageLayer.ListCartItems(ctx, userID)
	if err != nil {
		return domain.Cart{}, err
	}
	cart := domain.NewCart(items)
	return cart, nil
}
