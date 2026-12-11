package services

import (
	"errors"
	"fmt"

	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/dto"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/models"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/utils"
	"gorm.io/gorm"
)


type OrderService struct {
	db *gorm.DB
}

func NewOrderService(db *gorm.DB) *OrderService {
	return &OrderService{db: db}
}

func validateCartForOrder(cart *models.Cart) error {
	if cart == nil || len(cart.CartItems) == 0 {
		return errors.New("cart is empty")
	}
	return nil
}

func (s *OrderService) CreateOrder(userID uint) (*dto.OrderResponse, error) {
	var orderResponse *dto.OrderResponse

	err := s.db.Transaction((func(tx *gorm.DB) error {

		var cart models.Cart
		if err := tx.Preload("CartItems.Product.Category").
			Where("user_id = ?", userID).
			First(&cart).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("cart is empty")
			}
			return err
		}

		if err := validateCartForOrder(&cart); err != nil {
			return err
		}

		var totalAmount float64
		var orderItems []models.OrderItem
		for i := range cart.CartItems {
			cartItem := &cart.CartItems[i]
			if cartItem.Quantity > cartItem.Product.Stock {
				return fmt.Errorf("insufficient stock" )
			}
			
			itemTotal := float64(cartItem.Quantity) * cartItem.Product.Price
			totalAmount += itemTotal
			orderItems = append(orderItems, models.OrderItem{
				ProductID: cartItem.ProductID,
				Quantity:  cartItem.Quantity,
				Price:     cartItem.Product.Price,
			})
			cartItem.Product.Stock -= cartItem.Quantity
			if err := tx.Save(&cartItem.Product).Error; err != nil {
				return err
			}
		}

		order := models.Order{
			UserID:      userID,
			Status:      models.OrderStatusPending,
			TotalAmount: totalAmount,
			OrderItems:  orderItems,
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}


		// clear cart
		if err := tx.Unscoped().Where("cart_id = ?", cart.ID).Delete(&models.CartItem{}).Error; err != nil {
			return err
		}

		response , err := s.getOrderResponse(tx,order.ID)
		if err != nil {
			return err
		}
		orderResponse = response
		return nil
	}))

	if err != nil {
		return nil, err
	}

	return orderResponse, nil

}

func (s *OrderService) GetOrders(userID uint ,page,limit int) ([]dto.OrderResponse,*utils.PaginationMeta,error) {
	if page < 1 {
		page = 1
	}

	if limit > 100 {
		limit = 100
	}

	if limit < 1 {
		limit = 1
	}

	offset := (page - 1) * limit

	var orders  []models.Order
	var total int64

	s.db.Model(&models.Order{}).Where("user_id=?",userID).Count(&total)

	if err := s.db.Preload("OrderItems.Product.Category").
	Where("user_id=?",userID).
	Order("created_at DESC").
	Offset(offset).
	Limit(limit).Find(&orders).Error;err!=nil{
		return nil,nil,err
	}

	response := make([]dto.OrderResponse,len(orders))
	for i := range orders {
		order := &orders[i]
		
		response[i] = *s.ConvertOrderToResponse(order)
		
	}

	totalPage := int((total + int64(limit) - 1) / int64(limit))

	pagenation := utils.PaginationMeta{
		Page: page,
		Limit: limit,
		Total: total,
		TotalPages: totalPage,
	}

	return response,&pagenation,nil


}

func (s *OrderService) GetOrder(userId, orderID uint) (*dto.OrderResponse,error) {
	var order models.Order

	if err :=s.db.Preload("OrderItems.Product.Category").
	Where("id=? AND user_id=?",orderID,userId).
	First(&order).Error;err!=nil{
		return nil,err
	}
	response := s.ConvertOrderToResponse(&order)

	return response,nil

}


func (s *OrderService) getOrderResponse(tx *gorm.DB, orderID uint) (*dto.OrderResponse, error) {
	var order models.Order
	if err := tx.Preload("OrderItems.Product.Category").First(&order, orderID).Error; err != nil {
		return nil, err
	}

	return s.ConvertOrderToResponse(&order), nil
}



func (s *OrderService) ConvertOrderToResponse(order *models.Order) (*dto.OrderResponse) {
	orderItems := make([]dto.OrderItemResponse, len(order.OrderItems))

	for i :=  range order.OrderItems {
		item := &order.OrderItems[i]
		orderItems[i] = dto.OrderItemResponse{
			ID:        item.ID,
			Product:  dto.ProductResponse{
				ID:          item.Product.ID,
				Name:        item.Product.Name,
				Description: item.Product.Description,
				Price:       item.Product.Price,
				Stock:       item.Product.Stock,
				SKU:         item.Product.SKU,
				IsActive:    item.Product.IsActive,
				Category:  dto.CategoryResponse{
					ID:   item.Product.Category.ID,
					Name: item.Product.Category.Name,
					Description: item.Product.Category.Description,
					IsActive:    item.Product.Category.IsActive,
				},
				
			},
			Quantity:  item.Quantity,
			Price:     item.Price,
			CreatedAt: item.CreatedAt,
		}
	}
	return &dto.OrderResponse{
		ID:          order.ID,
		UserID:      order.UserID,
		Status:      string(order.Status),
		TotalAmount: order.TotalAmount,
		OrderItems:  orderItems,
		CreatedAt:   order.CreatedAt,
	}
}