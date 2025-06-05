package repository

import "gitlab.com/whodo-projects/saas/whodo-api-categories/internal/domain/models"

// import models "GoModuleCommon/domain/models"

type CategoryRepository interface {
	Create(customer *models.Category) error
	Update(customer *models.Category) error
	Delete(id int64) error
	FindByID(id int64) (*models.Category, error)
	ListAll() ([]models.Category, error)
}
