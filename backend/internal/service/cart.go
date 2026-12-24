package service

import (
	"context"
	"errors"

	"github.com/superdev-tech/sda-shop/backend/internal/kernel/domain"
)

// ตุ่มเรื่องตะกร้า (ทุกตุ่มรับ userID จาก token ตะกร้าจึงเป็นของคนที่ login อยู่เสมอ)

// error ที่ handler ต้องแปลงเป็น HTTP status
var (
	// ErrOutOfStock จำนวนที่ต้องการเกินสต็อกที่เหลือ
	ErrOutOfStock = errors.New("สินค้าในสต็อกไม่พอ")

	// ErrCartItemNotFound สินค้านี้ไม่ได้อยู่ในตะกร้า
	ErrCartItemNotFound = errors.New("ไม่มีสินค้านี้ในตะกร้า")
)

// findCartItem หาสินค้าในตะกร้าจาก productID
func findCartItem(cart domain.Cart, productID int64) (domain.CartItem, bool) {
	for _, it := range cart.Items {
		if it.ProductID == productID {
			return it, true
		}
	}
	return domain.CartItem{}, false
}

// GetCart คืนตะกร้าของผู้ใช้พร้อมยอดรวม
func (a *Adapter) GetCart(ctx context.Context, userID int64) (domain.Cart, error) {
	items, err := a.ports.StorageLayer.ListCartItems(ctx, userID)
	if err != nil {
		return domain.Cart{}, err
	}
	cart := domain.NewCart(items)
	return cart, nil
}

// AddToCart ใส่สินค้าลงตะกร้า ถ้ามีอยู่แล้วบวกจำนวนเพิ่ม แล้วคืนตะกร้าล่าสุด
// จำนวนรวมในตะกร้าห้ามเกินสต็อก
func (a *Adapter) AddToCart(ctx context.Context, userID, productID int64, quantity int) (domain.Cart, error) {
	product, err := a.ports.StorageLayer.FindProductByID(ctx, productID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Cart{}, ErrProductNotFound
	}
	if err != nil {
		return domain.Cart{}, err
	}

	cart, err := a.GetCart(ctx, userID)
	if err != nil {
		return domain.Cart{}, err
	}
	inCart := 0
	if it, ok := findCartItem(cart, productID); ok {
		inCart = it.Quantity
	}
	if inCart+quantity > product.Stock {
		return domain.Cart{}, ErrOutOfStock
	}

	if err := a.ports.StorageLayer.AddCartItem(ctx, userID, productID, quantity); err != nil {
		return domain.Cart{}, err
	}
	return a.GetCart(ctx, userID)
}

// UpdateCartItem เปลี่ยนจำนวนของสินค้าที่อยู่ในตะกร้าแล้ว แล้วคืนตะกร้าล่าสุด
func (a *Adapter) UpdateCartItem(ctx context.Context, userID, productID int64, quantity int) (domain.Cart, error) {
	cart, err := a.GetCart(ctx, userID)
	if err != nil {
		return domain.Cart{}, err
	}
	it, ok := findCartItem(cart, productID)
	if !ok {
		return domain.Cart{}, ErrCartItemNotFound
	}
	if quantity > it.Stock {
		return domain.Cart{}, ErrOutOfStock
	}

	err = a.ports.StorageLayer.UpdateCartItem(ctx, userID, productID, quantity)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Cart{}, ErrCartItemNotFound
	}
	if err != nil {
		return domain.Cart{}, err
	}
	return a.GetCart(ctx, userID)
}

// RemoveCartItem เอาสินค้าออกจากตะกร้า
func (a *Adapter) RemoveCartItem(ctx context.Context, userID, productID int64) (domain.Cart, error) {
	err := a.ports.StorageLayer.RemoveCartItem(ctx, userID, productID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Cart{}, ErrCartItemNotFound
	}

	if err != nil {
		return domain.Cart{}, err
	}
	return a.GetCart(ctx, userID)
}
