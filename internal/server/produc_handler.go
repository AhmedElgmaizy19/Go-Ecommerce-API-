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

func (s *Server) createProduct(c *gin.Context) {
	var req dto.CreateProductRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request payload", err)
		return
	}

	productServices := services.NewProductService(s.db)

	product, err := productServices.CreateProudct(&req)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to create product", err)
		return
	}

	utils.CreatedResponse(c, "Product created successfully", product)
}



func (s *Server) getProducts(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil {
		utils.BadRequestResponse(c, "Invalid page parameter", err)
		return
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil {
		utils.BadRequestResponse(c, "Invalid limit parameter", err)
		return
	}

	productServices := services.NewProductService(s.db)

	products, paginationMeta, err := productServices.GetProudcts(page, limit)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to retrieve products", err)
		return
	}

	utils.PaginatedSuccessResponse(c, "Products retrieved successfully", products, *paginationMeta)
}



func (s *Server) getProduct(c *gin.Context) {
	id , err :=  strconv.ParseUint(c.Param("id"),10,32)
	if err != nil {
		utils.BadRequestResponse(c, "Invalid product ID", err)
		return
	}

	productServices := services.NewProductService(s.db)

	product, err := productServices.GetProudct(uint(id))
	if err != nil {
		utils.NotFoundResponse(c, "Failed to retrieve product")
		return
	}

	utils.SuccessResponse(c, "Product retrieved successfully", product)
}


func (s *Server) updateProduct(c *gin.Context) {
	id , err :=  strconv.ParseUint(c.Param("id"),10,32)
	if err != nil {
		utils.BadRequestResponse(c, "Invalid product ID", err)
		return
	}

	var req dto.UpdateProductRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request payload", err)
		return
	}

	productServices := services.NewProductService(s.db)

	product, err := productServices.UpdateProudct(uint(id), &req)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to update product", err)
		return
	}

	utils.SuccessResponse(c, "Product updated successfully", product)
}


func (s *Server) deleteProduct(c *gin.Context) {
	id , err :=  strconv.ParseUint(c.Param("id"),10,32)
	if err != nil {
		utils.BadRequestResponse(c, "Invalid product ID", err)
		return
	}

	productServices := services.NewProductService(s.db)

	err = productServices.DeleteProudct(uint(id))
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to delete product", err)
		return
	}

	utils.SuccessResponse(c, "Product deleted successfully", nil)
}