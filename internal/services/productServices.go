package services

import (
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/dto"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/models"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/utils"
	"gorm.io/gorm"
)


type ProductService struct {
	db *gorm.DB
}


func NewProductService(db *gorm.DB) *ProductService {
	return &ProductService{
		db: db,
	}
}




func (p *ProductService) CreateCategory(categoryRequest *dto.CreateCategoryRequest) (*dto.CategoryResponse, error) {
	category := models.Category{
		Name: categoryRequest.Name,
		Description: categoryRequest.Description,
	}

	if err := p.db.Create(&category).Error; err != nil {
		return nil, err
	}

	return &dto.CategoryResponse{
		ID:   category.ID,
		Name: category.Name,
		Description: category.Description,
		IsActive: category.IsActive,
		CreatedAt: category.CreatedAt,
		UpdatedAt: category.UpdatedAt,
	}, nil
}


func (p *ProductService) GetCategories()([]*dto.CategoryResponse,error) {
	var categories []models.Category

	if err := p.db.Where("is_active=?",true).Find(&categories).Error;err!=nil {
		return nil,err
	}

	response := make([]*dto.CategoryResponse,len(categories))

	for i := range categories {
		response[i] = &dto.CategoryResponse{
			ID: categories[i].ID,
			Name: categories[i].Name,
			Description: categories[i].Description,
			IsActive: categories[i].IsActive,
			CreatedAt: categories[i].CreatedAt,
			UpdatedAt: categories[i].UpdatedAt,
		}
	}
	return response, nil
}

func (p *ProductService)UpdateCategory(id uint , req *dto.UpdateCategoryRequest) (*dto.CategoryResponse,error) {
	var category models.Category

	if err := p.db.First(&category,id).Error; err != nil {
		return nil,err
	}

	category.Name = req.Name
	category.Description = req.Description
	if req.IsActive != nil {
			category.IsActive = *req.IsActive

	}

	if err := p.db.Save(&category).Error; err!= nil {
		return nil,err
	}


	return &dto.CategoryResponse{
		ID:   category.ID,
		Name: category.Name,
		Description: category.Description,
		IsActive: category.IsActive,
		CreatedAt: category.CreatedAt,
		UpdatedAt: category.UpdatedAt,
	}, nil

}


func (p *ProductService) DeleteCategory(id uint) error {
	var category models.Category
	return p.db.Delete(&category, id).Error
}

func (p *ProductService) CreateProudct(req *dto.CreateProductRequest)(*dto.ProductResponse,error) {
	product := models.Product{
		CategoryID:req.CategoryID,
		Name: req.Name,
		Description: req.Description,
		Price: req.Price,
		Stock: req.Stock,
		SKU: req.SKU,
	}

	if err := p.db.Create(&product).Error;err!= nil {
		return nil,err
	} 

	return p.GetProudct(product.ID)
}

func (p *ProductService) GetProudcts(page int,limit int) ([]dto.ProductResponse,*utils.PaginationMeta,error){
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	offset := (page -1)*limit // if i want page 2 so 2-1 = 1 *10 = 10 i will offset first ten proudcts
	var proudcts  []models.Product
	var total int64

	p.db.Model(&models.Product{}).Where("is_active=?",true).Count(&total)

	if err := p.db.Preload("Category").Preload("Images").Where(
		"is_active=?",true).Offset(offset).Limit(limit).Find(&proudcts).Error;err!=nil{
			return nil,nil,err
	}

	response := make([]dto.ProductResponse,len(proudcts))

	for i := range proudcts {
		response[i] = *p.ConvertToProudctResponse(&proudcts[i])
	}
	
	totalPages := int( (total + int64(limit) -1 )/int64(limit) )

	meta := &utils.PaginationMeta{
		Page: page,
		Limit: limit,
		Total: total,
		TotalPages: totalPages,


	}

	return response,meta,nil

}

func (p *ProductService) GetProudct(id uint) (*dto.ProductResponse,error) {
	var product models.Product

		if err:= p.db.Preload("Category").Preload("Images").First(&product,id).Error;err!=nil{
			return nil,err
		}
		return p.ConvertToProudctResponse(&product),nil
}

func (p *ProductService) UpdateProudct(id uint,req *dto.UpdateProductRequest)(*dto.ProductResponse,error) {
	var product  models.Product

	if err := p.db.First(&product,id).Error;err!=nil{
		return nil,err
	}

	product.CategoryID = req.CategoryID
	product.Name = req.Name
	product.Description = req.Description
	product.Price =  req.Price
	product.Stock = req.Stock
	if req.IsActive!=nil{
		product.IsActive = *req.IsActive
	}

	if err:= p.db.Save(&product).Error;err!=nil{
		return nil,err
	}

	return p.GetProudct(id)
}

func (p *ProductService) DeleteProudct(id uint) error {
	return p.db.Delete(&models.Product{},id).Error
}



func (p *ProductService) AddProductImage(productID uint, URL string, altText string) (error) {
	var count int64
	p.db.Model(&models.ProductImage{}).Where("product_id = ?", productID).Count(&count)

	productImage := models.ProductImage{
		ProductID: productID,
		URL:       URL,
		AltText:   altText,
		IsPrimary: count == 0, // Set as primary if it's the first image
	}

	return  p.db.Create(&productImage).Error
}


func (p *ProductService) ConvertToProudctResponse(product *models.Product) *dto.ProductResponse {
	images := make([]dto.ProductImageResponse, len(product.Images))
	for i := range product.Images {
		images[i] = dto.ProductImageResponse{
			ID:  	product.Images[i].ID,
			URL: 	product.Images[i].URL,
			AltText: product.Images[i].AltText,
			IsPrimary: product.Images[i].IsPrimary,
			CreatedAt: product.Images[i].CreatedAt,
		}
	}

	return &dto.ProductResponse{
		ID:          product.ID,
		CategoryID:  product.CategoryID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		SKU:         product.SKU,
		IsActive:    product.IsActive,
		Category: dto.CategoryResponse{
			ID:          product.Category.ID,
			Name:        product.Category.Name,
			Description: product.Category.Description,
			IsActive:    product.Category.IsActive,
			CreatedAt:   product.Category.CreatedAt,
			UpdatedAt:   product.Category.UpdatedAt,
		},
		Images:    images,
		CreatedAt: product.CreatedAt,
		UpdatedAt: product.UpdatedAt,
	}
}