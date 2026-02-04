package v1_test

import (
	"net/http"
	"testing"

	"github.com/brahimrizqHireme/go-rest-api/internal/app/domain"
	"github.com/stretchr/testify/assert"
)

func TestCreateResidence(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.Cleanup(t)

	t.Run("should create a residence successfully", func(t *testing.T) {
		assert := assert.New(t)

		input := map[string]any{
			"name":        "Mountain Resort",
			"destination": "Alps, Switzerland",
			"description": "A beautiful mountain resort",
			"price":       250,
			"popularity":  80,
		}

		rec := suite.MakeRequest(t, http.MethodPost, "/api/v1/residences", input)

		assert.Equal(http.StatusCreated, rec.Code)

		response := ParseResponse[domain.Residence](t, rec)
		assert.Equal("Mountain Resort", response.Name)
		assert.Equal("Alps, Switzerland", response.Destination)
		assert.Equal(250, response.Price)
		assert.NotEmpty(response.ID)
		assert.Equal(int64(1), suite.GetResidenceCount(t))
	})

	t.Run("should fail with missing required fields", func(t *testing.T) {
		assert := assert.New(t)

		input := map[string]any{
			"description": "Missing required fields",
		}

		rec := suite.MakeRequest(t, http.MethodPost, "/api/v1/residences", input)

		assert.Equal(http.StatusUnprocessableEntity, rec.Code)
	})

	t.Run("should fail with invalid price (zero)", func(t *testing.T) {
		assert := assert.New(t)

		input := map[string]any{
			"name":        "Test Residence",
			"destination": "Test City",
			"price":       0,
		}

		rec := suite.MakeRequest(t, http.MethodPost, "/api/v1/residences", input)

		assert.Equal(http.StatusUnprocessableEntity, rec.Code)
	})
}

func TestGetResidenceByID(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.Cleanup(t)

	t.Run("should get a residence by ID", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "Test Residence",
			Destination: "Test City",
			Description: "A test description",
			Price:       200,
			Popularity:  75,
			Status:      "active",
		}
		suite.CreateTestResidence(t, residence)

		rec := suite.MakeRequest(t, http.MethodGet, "/api/v1/residences/"+residenceID, nil)

		assert.Equal(http.StatusOK, rec.Code)

		response := ParseResponse[domain.Residence](t, rec)
		assert.Equal(residenceID, response.ID)
		assert.Equal("Test Residence", response.Name)
	})

	t.Run("should return 404 for non-existent residence", func(t *testing.T) {
		assert := assert.New(t)

		nonExistentID := NewUUID()
		rec := suite.MakeRequest(t, http.MethodGet, "/api/v1/residences/"+nonExistentID, nil)

		assert.Equal(http.StatusNotFound, rec.Code)
	})

	t.Run("should include accommodations in response", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		accID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "Residence With Accommodation",
			Destination: "Test City",
			Price:       300,
			Status:      "active",
			Accommodations: []domain.Accommodation{
				{
					ID:          accID,
					ResidenceID: residenceID,
					Name:        "Suite 101",
					Type:        "suite",
					MaxCapacity: 4,
				},
			},
		}
		suite.DB.Create(residence)

		rec := suite.MakeRequest(t, http.MethodGet, "/api/v1/residences/"+residenceID, nil)

		assert.Equal(http.StatusOK, rec.Code)

		response := ParseResponse[domain.Residence](t, rec)
		assert.Len(response.Accommodations, 1)
	})
}

func TestListResidences(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.Cleanup(t)

	t.Run("", func(t *testing.T) {
		assert := assert.New(t)

		suite.SeedResidences(t, 3)

		rec := suite.MakeRequest(t, http.MethodGet, "/api/v1/residences", nil)

		assert.Equal(http.StatusOK, rec.Code)
	})

	t.Run("should list all residences with paginate results", func(t *testing.T) {
		assert := assert.New(t)

		paginationSuite := SetupTestSuite(t)
		defer paginationSuite.Cleanup(t)

		paginationSuite.SeedResidences(t, 5)

		rec := paginationSuite.MakeRequest(t, http.MethodGet, "/api/v1/residences?page=1&per_page=2", nil)

		assert.Equal(http.StatusOK, rec.Code)
	})
}

func TestUpdateResidence(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.Cleanup(t)

	t.Run("should update a residence", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "Original Name",
			Destination: "Original City",
			Price:       100,
			Status:      "active",
		}
		suite.CreateTestResidence(t, residence)

		input := map[string]any{
			"name":  "Updated Name",
			"price": 200,
		}

		rec := suite.MakeRequest(t, http.MethodPatch, "/api/v1/residences/"+residenceID, input)

		assert.Equal(http.StatusOK, rec.Code)

		response := ParseResponse[domain.Residence](t, rec)
		assert.Equal("Updated Name", response.Name)
		assert.Equal(200, response.Price)
		assert.Equal("Original City", response.Destination)
	})

}

func TestDeleteResidence(t *testing.T) {
	suite := SetupTestSuite(t)
	defer suite.Cleanup(t)

	t.Run("should delete a residence", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "To Be Deleted",
			Destination: "City",
			Price:       100,
			Status:      "active",
		}
		suite.CreateTestResidence(t, residence)

		assert.NotNil(suite.GetResidenceByID(t, residenceID), "residence should exist before deletion")

		rec := suite.MakeRequest(t, http.MethodDelete, "/api/v1/residences/"+residenceID, nil)

		assert.Equal(http.StatusNoContent, rec.Code)
		assert.Nil(suite.GetResidenceByID(t, residenceID), "residence should be deleted")
	})

	t.Run("should return 404 for non-existent residence", func(t *testing.T) {
		assert := assert.New(t)

		nonExistentID := NewUUID()
		rec := suite.MakeRequest(t, http.MethodDelete, "/api/v1/residences/"+nonExistentID, nil)

		assert.Equal(http.StatusNotFound, rec.Code)
	})

	t.Run("should cascade delete accommodations", func(t *testing.T) {
		assert := assert.New(t)

		residenceID := NewUUID()
		residence := &domain.Residence{
			ID:          residenceID,
			Name:        "Cascade Delete Test",
			Destination: "City",
			Price:       100,
			Status:      "active",
		}
		suite.CreateTestResidence(t, residence)

		accID := NewUUID()
		accommodation := &domain.Accommodation{
			ID:          accID,
			ResidenceID: residenceID,
			Name:        "Room 1",
			Type:        "room",
			MaxCapacity: 2,
		}
		suite.DB.Create(accommodation)

		assert.Equal(int64(1), suite.GetAccommodationCount(t, residenceID), "accommodation should exist before deletion")

		rec := suite.MakeRequest(t, http.MethodDelete, "/api/v1/residences/"+residenceID, nil)

		assert.Equal(http.StatusNoContent, rec.Code)
		assert.Equal(int64(0), suite.GetAccommodationCount(t, residenceID), "accommodations should be cascade deleted")
	})
}
