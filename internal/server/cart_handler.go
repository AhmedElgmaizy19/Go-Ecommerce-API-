package server

import (
	"strconv"

	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/dto"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/utils"
	"github.com/gin-gonic/gin"
)


func (s *Server) GetCart(c *gin.Context) {
	id := c.GetUint("user_id")

	cart , err := s.cartService.GetCart(id)
	if err != nil {
		utils.NotFoundResponse(c,"cart not found")
}

utils.SuccessResponse(c, "cart retrieved successfully", cart)

}


func (s *Server) AddToCart(c *gin.Context) {
	id := c.GetUint("user_id")

	var req *dto.AddToCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "invalid request body", err)
		return
	}

	cart,err := s.cartService.AddToCart(id, req)
	if err != nil {
		utils.InternalServerErrorResponse(c, "failed to add product to cart",err)
		return
	}

	utils.SuccessResponse(c, "product added to cart successfully", cart)
}


func (s *Server) UpdateCartItem(c *gin.Context) {
	userID := c.GetUint("user_id")
	id ,err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(c, "invalid item ID", err)
		return
	}

	var req *dto.UpdateCartItemRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "invalid request body", err)
		return
	}

	cart, err := s.cartService.UpdateCartItem(userID, uint(id), req)
	if err != nil {
		utils.InternalServerErrorResponse(c, "failed to update cart item", err)
		return
	}

	utils.SuccessResponse(c, "cart item updated successfully", cart)
}


func (s *Server) RemoveFromCart(c *gin.Context) {
	userID := c.GetUint("user_id")
	id , err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.BadRequestResponse(c, "invalid item ID", err)
		return
	}

	err = s.cartService.RemoveFromCart(userID, uint(id))
	if err != nil {
		utils.InternalServerErrorResponse(c, "failed to remove cart item", err)
		return
	}

	utils.NoContentResponse(c, "cart item removed successfully",)
}	