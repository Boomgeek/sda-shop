package service

import (
	"context"
	"errors"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ตุ่มเรื่องคำสั่งซื้อ
// error ที่ handler ต้องแปลงเป็น HTTP status
var (
	// ErrCartEmpty ตะกร้าว่าง สั่งซื้อไม่ได้
	ErrCartEmpty = errors.New("ตะกร้าว่าง")
	// ErrOrderNotFound ไม่มีคำสั่งซื้อเลขนี้
	ErrOrderNotFound = errors.New("ไม่พบคำสั่งซื้อ")
	// ErrOrderForbidden มีคำสั่งซื้อเลขนี้ แต่เป็นของคนอื่น
	ErrOrderForbidden = errors.New("คำสั่งซื้อนี้ไม่ใช่ของผู้ใช้คนนี้")
)

// ListAllOrders คืนคำสั่งซื้อของทุกคนสำหรับหน้าหลังร้าน
// ไม่มีคำสั่งซื้อเลยก็คืน slice ว่าง (JSON เป็น [] ไม่ใช่ null)
func (a *Adapter) ListAllOrders(ctx context.Context) ([]domain.AdminOrder, error) {
	orders, err := a.ports.StorageLayer.ListAllOrders(ctx)
	if err != nil {
		return nil, err
	}
	if orders == nil {
		orders = []domain.AdminOrder{}
	}
	return orders, nil
}

// CreateOrder สร้างคำสั่งซื้อจากของในตะกร้า
// คัดลอกชื่อและราคาสินค้าไว้ในคำสั่งซื้อ ร้านเปลี่ยนราคาภายหลัง ใบเก่าก็ไม่เปลี่ยนตาม
func (a *Adapter) CreateOrder(ctx context.Context, userID int64) (domain.Order, error) {
	cart, err := a.GetCart(ctx, userID)
	if err != nil {
		return domain.Order{}, err
	}
	if len(cart.Items) == 0 {
		return domain.Order{}, ErrCartEmpty
	}

	order := domain.Order{
		UserID:      userID,
		Status:      domain.OrderPending,
		TotalSatang: cart.TotalSatang,
		Items:       []domain.OrderItem{},
	}

	for _, it := range cart.Items {
		if it.Quantity > it.Stock {
			return domain.Order{}, ErrOutOfStock
		}
		order.Items = append(order.Items, domain.OrderItem{
			ProductID:   it.ProductID,
			ProductName: it.Name,
			PriceSatang: it.PriceSatang,
			Quantity:    it.Quantity,
		})
	}

	created, err := a.ports.StorageLayer.CreateOrder(ctx, order)
	if errors.Is(err, domain.ErrOutOfStock) {
		return domain.Order{}, ErrOutOfStock
	}
	return created, err
}

// ListMyOrders คืนคำสั่งซื้อของผู้ใช้ที่ login อยู่ ใหม่สุดอยู่บน
func (a *Adapter) ListMyOrders(ctx context.Context, userID int64) ([]domain.Order, error) {
	return a.ports.StorageLayer.ListOrdersByUser(ctx, userID)
}

// GetMyOrder คืนคำสั่งซื้อหนึ่งใบ ต้องเป็นของผู้ใช้ที่ login อยู่เท่านั้น
// ไม่มีใบนี้ → ErrOrderNotFound · เป็นของคนอื่น → ErrOrderForbidden
func (a *Adapter) GetMyOrder(ctx context.Context, userID, orderID int64) (domain.Order, error) {
	order, err := a.ports.StorageLayer.FindOrderByID(ctx, orderID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Order{}, ErrOrderNotFound
	}
	if err != nil {
		return domain.Order{}, err
	}
	if order.UserID != userID {
		return domain.Order{}, ErrOrderForbidden
	}
	return order, nil
}
