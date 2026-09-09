package server

import (
	"strconv"

	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/dto"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/services"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/utils"
	"github.com/gin-gonic/gin"
)




func (s *Server) createCategory(c *gin.Context) {
	var req dto.CreateCategoryRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request payload", err)
		return
	}

	productServices := services.NewProductService(s.db)

	
	category, err := productServices.CreateCategory(&req)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to create category", err)
		return
	}

	utils.CreatedResponse(c, "Category created successfully", category)
}

func (s *Server) getCategories(c *gin.Context) {
	productServices := services.NewProductService(s.db)

	categories, err := productServices.GetCategories()
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to retrieve categories", err)
		return
	}

	utils.SuccessResponse(c, "Categories retrieved successfully", categories)
}




func (s *Server) updateCategory(c *gin.Context) {
	id , err :=  strconv.ParseUint(c.Param("id"),10,32)
	if err != nil {
		utils.BadRequestResponse(c, "Invalid category ID", err)
		return
	}

	var req dto.UpdateCategoryRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request payload", err)
		return
	}

	productServices := services.NewProductService(s.db)

	category, err := productServices.UpdateCategory(uint(id), &req)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to update category", err)
		return
	}

	utils.SuccessResponse(c, "Category updated successfully", category)
}



func (s *Server) deleteCategory(c *gin.Context) {
	id , err :=  strconv.ParseUint(c.Param("id"),10,32)
	if err != nil {
		utils.BadRequestResponse(c, "Invalid category ID", err)
		return
	}

	productServices := services.NewProductService(s.db)

	err = productServices.DeleteCategory(uint(id))
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to delete category", err)
		return
	}

	utils.SuccessResponse(c, "Category deleted successfully", nil)
}






