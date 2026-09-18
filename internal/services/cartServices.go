package services

import (
	"errors"

	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/dto"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CartService struct {
	db *gorm.DB
}

func NewCartService(db *gorm.DB) *CartService {
	return &CartService{db: db}
}

func (c *CartService) GetCart(userID uint) (*dto.CartResponse, error) {
	var cart models.Cart

	err := c.db.Preload("CartItems.Product.Category").Where("user_id = ?", userID).First(&cart).Error

	if err != nil {
		return nil, err
	}
	return c.convertToCartResponse(&cart), nil

}

func (c *CartService) AddToCart(userID uint, req *dto.AddToCartRequest) (*dto.CartResponse, error) {
	err := c.db.Transaction(func(tx *gorm.DB) error {
		var product models.Product
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, req.ProductID).Error; err != nil {
			return errors.New("product not found")
		}

		var cart models.Cart
		if err := tx.Where("user_id = ?", userID).FirstOrCreate(&cart, models.Cart{UserID: userID}).Error; err != nil {
			return err
		}

		var cartItem models.CartItem
		err := tx.Unscoped().Where("cart_id = ? AND product_id = ?", cart.ID, req.ProductID).First(&cartItem).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			cartItem = models.CartItem{
				CartID:    cart.ID,
				ProductID: req.ProductID,
				Quantity:  req.Quantity,
			}
		} else if err != nil {
			return err
		} else if cartItem.DeletedAt.Valid {
			cartItem.Quantity = req.Quantity
			cartItem.DeletedAt = gorm.DeletedAt{}
		} else {
			cartItem.Quantity += req.Quantity
		}

		if cartItem.Quantity > product.Stock {
			return errors.New("insufficient stock")
		}

		return tx.Save(&cartItem).Error
	})
	if err != nil {
		return nil, err
	}

	return c.GetCart(userID)
}

func (c *CartService) UpdateCartItem(userId, itemID uint, req *dto.UpdateCartItemRequest) (*dto.CartResponse, error) {
	var cartItem models.CartItem
	if err := c.db.Joins("JOIN carts ON carts.id = cart_items.cart_id").
		Where("carts.user_id = ? AND cart_items.id = ?", userId, itemID).
		First(&cartItem).Error; err != nil {
		return nil, errors.New("cart item not found")
	}
	var product models.Product
	if err := c.db.First(&product, cartItem.ProductID).Error; err != nil {
		return nil, errors.New("product not found")
	}

	if req.Quantity < product.Stock {
		return nil, errors.New("insufficient stock")
	}
	cartItem.Quantity = req.Quantity
	if err := c.db.Save(&cartItem).Error; err != nil {
		return nil, err
	}

	return c.GetCart(userId)

}

func (s *CartService) RemoveFromCart(userID, itemID uint) error {
	return s.db.Where("id = ? AND cart_id IN (?)", itemID,
		s.db.Select("id").Table("carts").
			Where("user_id = ?", userID)).
		Delete(&models.CartItem{}).Error
}

func (c *CartService) convertToCartResponse(cart *models.Cart) *dto.CartResponse {
	cartItems := make([]dto.CartItemResponse, len(cart.CartItems))
	var total float64

	for i, item := range cart.CartItems {
		subtotal := float64(item.Quantity) * (item.Product.Price)
		total += subtotal
		cartItems[i] = dto.CartItemResponse{
			ID: item.ID,
			Product: dto.ProductResponse{
				ID:          item.Product.ID,
				Name:        item.Product.Name,
				Description: item.Product.Description,
				Price:       item.Product.Price,
				Stock:       item.Product.Stock,
				SKU:         item.Product.SKU,
				IsActive:    item.Product.IsActive,
				Category: dto.CategoryResponse{
					ID:          item.Product.Category.ID,
					Name:        item.Product.Category.Name,
					Description: item.Product.Category.Description,
					IsActive:    item.Product.Category.IsActive,
				},
			},
			Quantity:  item.Quantity,
			Subtotal:  subtotal,
			CreatedAt: item.CreatedAt,
			UpdatedAt: item.UpdatedAt,
		}

	}

	return &dto.CartResponse{
		ID:        cart.ID,
		UserID:    cart.UserID,
		CartItems: cartItems,
		Total:     total,
		CreatedAt: cart.CreatedAt,
		UpdatedAt: cart.UpdatedAt,
	}
}
