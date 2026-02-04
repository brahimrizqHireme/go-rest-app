package v1_test

import (
	"net/http"
	"testing"

	"github.com/brahimrizqHireme/go-rest-api/internal/app/domain"
	"github.com/stretchr/testify/assert"
)

func TestCreateAccommodation(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.Cleanup(t)

	t.Run("should create an accommodation successfully", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "Test Residence",
			Destination: "Test City",
			Price:       200,
			Status:      "active",
		}
		suite.CreateTestResidence(t, residence)

		input := map[string]any{
			"type":         "cottage",
			"name":         "Cozy Cottage",
			"stock":        5,
			"max_capacity": 4,
			"photos":       []string{"https://example.com/photo1.jpg"},
			"rooms":        2,
			"bathrooms":    1,
			"surface":      50,
			"has_wifi":     true,
		}

		rec := suite.MakeRequest(t, http.MethodPost, "/api/v1/residences/"+residenceID+"/accommodations", input)

		assert.Equal(http.StatusCreated, rec.Code)

		response := ParseResponse[domain.Accommodation](t, rec)
		assert.Equal("Cozy Cottage", response.Name)
		assert.Equal("cottage", response.Type)
		assert.Equal(4, response.MaxCapacity)
		assert.NotEmpty(response.ID)
		assert.Equal(int64(1), suite.GetAccommodationCount(t, residenceID))
	})

	t.Run("should fail with non-existent residence", func(t *testing.T) {
		assert := assert.New(t)

		input := map[string]any{
			"type":         "cottage",
			"name":         "Cozy Cottage",
			"max_capacity": 4,
			"photos":       []string{"https://example.com/photo1.jpg"},
			"surface":      50,
		}

		nonExistentID := NewUUID()
		rec := suite.MakeRequest(t, http.MethodPost, "/api/v1/residences/"+nonExistentID+"/accommodations", input)

		assert.Equal(http.StatusNotFound, rec.Code)
	})

	t.Run("should fail with missing required fields", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "Test Residence 2",
			Destination: "Test City",
			Price:       200,
			Status:      "active",
		}
		suite.CreateTestResidence(t, residence)

		input := map[string]any{
			"name": "Missing fields",
		}

		rec := suite.MakeRequest(t, http.MethodPost, "/api/v1/residences/"+residenceID+"/accommodations", input)

		assert.Equal(http.StatusUnprocessableEntity, rec.Code)
	})
}

func TestGetAccommodationByID(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.Cleanup(t)

	t.Run("should get an accommodation by ID", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "Test Residence",
			Destination: "Test City",
			Price:       200,
			Status:      "active",
		}
		suite.CreateTestResidence(t, residence)

		accID := NewUUID()
		accommodation := &domain.Accommodation{
			ID:          accID,
			ResidenceID: residenceID,
			Type:        "cottage",
			Name:        "Test Cottage",
			MaxCapacity: 4,
			Stock:       3,
		}
		suite.DB.Create(accommodation)

		rec := suite.MakeRequest(t, http.MethodGet, "/api/v1/residences/"+residenceID+"/accommodations/"+accID, nil)

		assert.Equal(http.StatusOK, rec.Code)

		response := ParseResponse[domain.Accommodation](t, rec)
		assert.Equal(accID, response.ID)
		assert.Equal("Test Cottage", response.Name)
		assert.Equal("cottage", response.Type)
	})

	t.Run("should return 404 for non-existent accommodation", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "Test Residence 2",
			Destination: "Test City",
			Price:       200,
			Status:      "active",
		}
		suite.CreateTestResidence(t, residence)

		nonExistentAccID := NewUUID()
		rec := suite.MakeRequest(t, http.MethodGet, "/api/v1/residences/"+residenceID+"/accommodations/"+nonExistentAccID, nil)

		assert.Equal(http.StatusNotFound, rec.Code)
	})

	t.Run("should return 404 for non-existent residence", func(t *testing.T) {
		assert := assert.New(t)

		nonExistentResID := NewUUID()
		someAccID := NewUUID()
		rec := suite.MakeRequest(t, http.MethodGet, "/api/v1/residences/"+nonExistentResID+"/accommodations/"+someAccID, nil)

		assert.Equal(http.StatusNotFound, rec.Code)
	})
}

func TestListAccommodations(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.Cleanup(t)

	t.Run("should list all accommodations for a residence", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "Test Residence",
			Destination: "Test City",
			Price:       200,
			Status:      "active",
		}
		suite.CreateTestResidence(t, residence)

		accommodations := []domain.Accommodation{
			{
				ID:          NewUUID(),
				ResidenceID: residenceID,
				Type:        "cottage",
				Name:        "Cottage 1",
				MaxCapacity: 4,
			},
			{
				ID:          NewUUID(),
				ResidenceID: residenceID,
				Type:        "special",
				Name:        "Special Suite",
				MaxCapacity: 6,
			},
		}
		for _, acc := range accommodations {
			suite.DB.Create(&acc)
		}

		rec := suite.MakeRequest(t, http.MethodGet, "/api/v1/residences/"+residenceID+"/accommodations", nil)

		assert.Equal(http.StatusOK, rec.Code)
	})

	t.Run("should return 404 for non-existent residence", func(t *testing.T) {
		assert := assert.New(t)

		nonExistentID := NewUUID()
		rec := suite.MakeRequest(t, http.MethodGet, "/api/v1/residences/"+nonExistentID+"/accommodations", nil)

		assert.Equal(http.StatusNotFound, rec.Code)
	})
}

func TestUpdateAccommodation(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.Cleanup(t)

	t.Run("should update an accommodation successfully", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "Test Residence",
			Destination: "Test City",
			Price:       200,
			Status:      "active",
		}
		suite.CreateTestResidence(t, residence)

		accID := NewUUID()
		accommodation := &domain.Accommodation{
			ID:          accID,
			ResidenceID: residenceID,
			Type:        "cottage",
			Name:        "Old Name",
			MaxCapacity: 4,
			Stock:       3,
		}
		suite.DB.Create(accommodation)

		input := map[string]any{
			"name":         "Updated Cottage Name",
			"max_capacity": 6,
			"has_wifi":     true,
		}

		rec := suite.MakeRequest(t, http.MethodPatch, "/api/v1/residences/"+residenceID+"/accommodations/"+accID, input)

		assert.Equal(http.StatusOK, rec.Code)

		response := ParseResponse[domain.Accommodation](t, rec)
		assert.Equal("Updated Cottage Name", response.Name)
		assert.Equal(6, response.MaxCapacity)
		assert.NotNil(response.HasWifi)
		assert.True(*response.HasWifi)
	})

	t.Run("should return 404 for non-existent accommodation", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "Test Residence 2",
			Destination: "Test City",
			Price:       200,
			Status:      "active",
		}
		suite.CreateTestResidence(t, residence)

		input := map[string]any{
			"name": "Updated Name",
		}

		nonExistentAccID := NewUUID()
		rec := suite.MakeRequest(t, http.MethodPatch, "/api/v1/residences/"+residenceID+"/accommodations/"+nonExistentAccID, input)

		assert.Equal(http.StatusNotFound, rec.Code)
	})
}

func TestDeleteAccommodation(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.Cleanup(t)

	t.Run("should delete an accommodation successfully", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "Test Residence",
			Destination: "Test City",
			Price:       200,
			Status:      "active",
		}
		suite.CreateTestResidence(t, residence)

		accID := NewUUID()
		accommodation := &domain.Accommodation{
			ID:          accID,
			ResidenceID: residenceID,
			Type:        "cottage",
			Name:        "To Be Deleted",
			MaxCapacity: 4,
		}
		suite.DB.Create(accommodation)

		assert.Equal(int64(1), suite.GetAccommodationCount(t, residenceID))

		rec := suite.MakeRequest(t, http.MethodDelete, "/api/v1/residences/"+residenceID+"/accommodations/"+accID, nil)

		assert.Equal(http.StatusNoContent, rec.Code)
		assert.Equal(int64(0), suite.GetAccommodationCount(t, residenceID))
	})

	t.Run("should return 404 for non-existent accommodation", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "Test Residence 2",
			Destination: "Test City",
			Price:       200,
			Status:      "active",
		}
		suite.CreateTestResidence(t, residence)

		nonExistentAccID := NewUUID()
		rec := suite.MakeRequest(t, http.MethodDelete, "/api/v1/residences/"+residenceID+"/accommodations/"+nonExistentAccID, nil)

		assert.Equal(http.StatusNotFound, rec.Code)
	})

	t.Run("should return 404 for non-existent residence", func(t *testing.T) {
		assert := assert.New(t)

		nonExistentResID := NewUUID()
		someAccID := NewUUID()
		rec := suite.MakeRequest(t, http.MethodDelete, "/api/v1/residences/"+nonExistentResID+"/accommodations/"+someAccID, nil)

		assert.Equal(http.StatusNotFound, rec.Code)
	})
}
