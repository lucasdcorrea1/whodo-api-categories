package v1

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api-categories/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// MockCategoryUseCase é um mock do caso de uso de categorias
type MockCategoryUseCase struct{}

func (m *MockCategoryUseCase) CreateCategory(category *models.Category) error {
	return nil
}

func (m *MockCategoryUseCase) UpdateCategory(category *models.Category) error {
	return nil
}

func (m *MockCategoryUseCase) DeleteCategory(id int64) error {
	return nil
}

func (m *MockCategoryUseCase) FindCategoryByID(id int64) (*models.Category, error) {
	return &models.Category{
		ID:   id,
		Name: "Test Category",
	}, nil
}

func (m *MockCategoryUseCase) ListCategories() ([]models.Category, error) {
	return []models.Category{
		{ID: 1, Name: "Category 1"},
		{ID: 2, Name: "Category 2"},
	}, nil
}

func setupRouter() (*gin.Engine, *MockCategoryUseCase, *hub.Hub) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(gin.Recovery())

	mockUseCase := &MockCategoryUseCase{}
	h := hub.NewHub()
	go h.Run()

	RegisterRoutes(router, mockUseCase, h)
	return router, mockUseCase, h
}

func TestCreateCategoryRoute(t *testing.T) {
	router, _, _ := setupRouter()

	tests := []struct {
		name       string
		payload    map[string]interface{}
		wantStatus int
	}{
		{
			name: "successful creation",
			payload: map[string]interface{}{
				"name": "New Category",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "empty payload",
			payload:    map[string]interface{}{},
			wantStatus: http.StatusCreated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonData, _ := json.Marshal(tt.payload)
			req, _ := http.NewRequest("POST", "/api/v1/category", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestUpdateCategoryRoute(t *testing.T) {
	router, _, _ := setupRouter()

	tests := []struct {
		name       string
		id         string
		payload    map[string]interface{}
		wantStatus int
	}{
		{
			name: "successful update",
			id:   "1",
			payload: map[string]interface{}{
				"name": "Updated Category",
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid id",
			id:         "invalid",
			payload:    map[string]interface{}{"name": "Test"},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonData, _ := json.Marshal(tt.payload)
			req, _ := http.NewRequest("PUT", "/api/v1/category/"+tt.id, bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestDeleteCategoryRoute(t *testing.T) {
	router, _, _ := setupRouter()

	tests := []struct {
		name       string
		id         string
		wantStatus int
	}{
		{
			name:       "successful deletion",
			id:         "1",
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid id",
			id:         "invalid",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("DELETE", "/api/v1/category/"+tt.id, nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestGetCategoryRoute(t *testing.T) {
	router, _, _ := setupRouter()

	tests := []struct {
		name       string
		id         string
		wantStatus int
	}{
		{
			name:       "existing category",
			id:         "1",
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid id",
			id:         "invalid",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/api/v1/category/"+tt.id, nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestListCategoriesRoute(t *testing.T) {
	router, _, _ := setupRouter()

	req, _ := http.NewRequest("GET", "/api/v1/category", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response []models.Category
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.NotEmpty(t, response)
}
