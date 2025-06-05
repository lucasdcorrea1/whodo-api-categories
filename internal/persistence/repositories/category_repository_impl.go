package repositories

import (
	// "GoModuleCommon/domain/models"
	"fmt"

	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/domain/repository"
	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/persistence/database"

	"gorm.io/gorm"
)

type categoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository cria uma nova instância de OrderRepository.
func NewCategoryRepository() repository.CategoryRepository {
	return &categoryRepository{
		db: database.GetDB(),
	}
}

func (r *categoryRepository) Create(customer *models.Category) error {
	result := r.db.Create(customer)
	if result.Error != nil {
		return fmt.Errorf("error inserting customer: %v", result.Error)
	}
	return nil
}

func (r *categoryRepository) Update(customer *models.Category) error {
	result := r.db.Model(&customer).Omit("created_at").Save(customer)

	if result.Error != nil {
		return fmt.Errorf("error updating customer: %v", result.Error)
	}
	return nil
}

func (r *categoryRepository) Delete(id int64) error {
	result := r.db.Delete(&models.Category{}, id)
	if result.Error != nil {
		return fmt.Errorf("error deleting customer: %v", result.Error)
	}
	return nil
}

func (r *categoryRepository) FindByID(id int64) (*models.Category, error) {
	var customer models.Category
	result := r.db.Preload("Subcategories").First(&customer, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("error finding customer: %v", result.Error)
	}
	return &customer, nil
}

func (r *categoryRepository) ListAll() ([]models.Category, error) {
	var categories []models.Category
	result := r.db.Preload("Subcategories").Find(&categories)
	if result.Error != nil {
		return nil, fmt.Errorf("error listing categories: %v", result.Error)
	}

	// Filter out categories that are indexed as subcategories
	var mainCategories []models.Category
	for _, category := range categories {
		if category.ParentID == nil { // Assuming ParentID indicates if it's a subcategory
			mainCategories = append(mainCategories, category)
		}
	}

	return mainCategories, nil
}
