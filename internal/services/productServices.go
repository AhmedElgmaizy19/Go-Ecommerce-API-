package services

import (
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/dto"
	"github.com/AhmedElgmaizy19/GO-Ecommerce/internal/models"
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

