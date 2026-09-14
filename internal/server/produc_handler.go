package server

import (
	"strconv"

	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/dto"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/utils"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/providers"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/services"
	"github.com/gin-gonic/gin"
)




func (s *Server) createCategory(c *gin.Context) {
	var req dto.CreateCategoryRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request payload", err)
		return
	}

	

	
	category, err := s.productService.CreateCategory(&req)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to create category", err)
		return
	}

	utils.CreatedResponse(c, "Category created successfully", category)
}

func (s *Server) getCategories(c *gin.Context) {

	categories, err := s.productService.GetCategories()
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

	
	category, err := s.productService.UpdateCategory(uint(id), &req)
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

	

	err = s.productService.DeleteCategory(uint(id))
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

	

	product, err := s.productService.CreateProudct(&req)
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

	

	products, paginationMeta, err := s.productService.GetProudcts(page, limit)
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

	

	product, err := s.productService.GetProudct(uint(id))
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

	

	product, err := s.productService.UpdateProudct(uint(id), &req)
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

	err = s.productService.DeleteProudct(uint(id))
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to delete product", err)
		return
	}

	utils.NoContentResponse(c, "Product deleted successfully")
}



func (s *Server) uploadProductImage(c *gin.Context) {
	id , err :=  strconv.ParseUint(c.Param("id"),10,32)
	if err != nil {
		utils.BadRequestResponse(c, "Invalid product ID", err)
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		utils.BadRequestResponse(c, "Failed to get image file", err)
		return
	}

	if file.Size > s.config.Upload.MaxSize { 
		utils.BadRequestResponse(c, "Image file too large", nil)
		return
	}
	uploadprovider := providers.NewLocalProvider(s.config.Upload.Path)
	upladService := services.NewUploadService(uploadprovider)


	url,err := upladService.UploadFile(file,uint(id))
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to upload product image", err)
		return
	}

	if err := s.productService.AddProductImage(uint(id),url,file.Filename);err!=nil{
		utils.InternalServerErrorResponse(c, "Failed to save product image", err)
		return
	}

	utils.SuccessResponse(c, "Product image uploaded successfully", gin.H{"image_url": url})
}