package server

import (
	"strconv"

	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/utils"
	"github.com/gin-gonic/gin"
)


func (s *Server) createOrderHandler(c *gin.Context) {
	userId := c.GetUint("user_id")

	order,err := s.orderService.CreateOrder(userId)
	if err!= nil {
		utils.BadRequestResponse(c,"invalid to create order",err)
		return
	}

	utils.CreatedResponse(c,"order created succssesfully",order)
	 
}


func (s *Server) getOrdersHandler(c *gin.Context) {
	userID := c.GetUint("user_id")
	
	page,_ := strconv.Atoi(c.DefaultQuery("page","1"))
	limit,_ := strconv.Atoi(c.DefaultQuery("limit","10"))

	orders,pagination,err := s.orderService.GetOrders(userID,page,limit)
	if err != nil {
		utils.InternalServerErrorResponse(c,"faild to fetch orders",err)
		return
	}

	utils.PaginatedSuccessResponse(c,"orders fetched sucssesfully",orders,*pagination)

}


func (s *Server) getOrderHandler(c *gin.Context) {
	userId := c.GetUint("user_id")
	orderId,err := strconv.ParseUint(c.Param("user_id"),10,32)
	if err != nil {
		utils.BadRequestResponse(c,"invalid order Id",err)
		return
	}

	order,err := s.orderService.GetOrder(userId,uint(orderId))

	if err != nil {
		utils.NotFoundResponse(c,"order not found")
		return
	}

	utils.SuccessResponse(c,"Order retrieved successfully",order)
}