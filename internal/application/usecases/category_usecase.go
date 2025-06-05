package usecases

import (
	// models "GoModuleCommon/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/domain/repository"
)

type CategoryUseCase interface {
	CreateCategory(customer *models.Category) error
	UpdateCategory(customer *models.Category) error
	DeleteCategory(id int64) error
	FindCategoryByID(id int64) (*models.Category, error)
	ListCategories() ([]models.Category, error)
}

type categoryUseCase struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryUsecase(categoryRepo repository.CategoryRepository) CategoryUseCase {
	return &categoryUseCase{categoryRepo: categoryRepo}
}

func (uc *categoryUseCase) CreateCategory(order *models.Category) error {
	return uc.categoryRepo.Create(order)
}

func (uc *categoryUseCase) UpdateCategory(order *models.Category) error {
	return uc.categoryRepo.Update(order)
}

func (uc *categoryUseCase) DeleteCategory(id int64) error {
	return uc.categoryRepo.Delete(id)
}

func (uc *categoryUseCase) FindCategoryByID(id int64) (*models.Category, error) {
	return uc.categoryRepo.FindByID(id)
}

func (uc *categoryUseCase) ListCategories() ([]models.Category, error) {
	return uc.categoryRepo.ListAll()
}
