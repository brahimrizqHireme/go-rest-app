package v1_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/brahimrizqHireme/go-rest-api/internal/app"
	"github.com/brahimrizqHireme/go-rest-api/internal/app/domain"
	"github.com/brahimrizqHireme/go-rest-api/internal/db"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewUUID() string {
	return uuid.New().String()
}

type TestSuite struct {
	DB     *gorm.DB
	Router http.Handler
}

func SetupTestSuite(t *testing.T) *TestSuite {
	t.Helper()
	require := require.New(t)

	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(err, "failed to connect to test database")

	sqlDB, err := database.DB()
	require.NoError(err)
	_, err = sqlDB.Exec("PRAGMA foreign_keys = ON")
	require.NoError(err)

	err = db.Migrate(database)
	require.NoError(err, "failed to migrate test database")

	router := app.NewRouter(database)

	return &TestSuite{
		DB:     database,
		Router: router,
	}
}

func (s *TestSuite) Cleanup(t *testing.T) {
	t.Helper()
	sqlDB, err := s.DB.DB()
	if err == nil {
		sqlDB.Close()
	}
}

func (s *TestSuite) CreateTestResidence(t *testing.T, residence *domain.Residence) *domain.Residence {
	t.Helper()
	require := require.New(t)
	require.NoError(s.DB.Create(residence).Error, "failed to create test residence")
	return residence
}

func (s *TestSuite) MakeRequest(t *testing.T, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	require := require.New(t)

	var reqBody *bytes.Buffer
	if body != nil {
		jsonBody, err := json.Marshal(body)
		require.NoError(err, "failed to marshal request body")
		reqBody = bytes.NewBuffer(jsonBody)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req := httptest.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	s.Router.ServeHTTP(rec, req)

	return rec
}

func ParseResponse[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	require := require.New(t)
	var result T
	require.NoError(json.NewDecoder(rec.Body).Decode(&result), "failed to parse response")
	return result
}

func (s *TestSuite) GetResidenceCount(t *testing.T) int64 {
	t.Helper()
	var count int64
	s.DB.Model(&domain.Residence{}).Count(&count)
	return count
}

func (s *TestSuite) GetResidenceByID(t *testing.T, id string) *domain.Residence {
	t.Helper()
	var residence domain.Residence
	if err := s.DB.First(&residence, "id = ?", id).Error; err != nil {
		return nil
	}
	return &residence
}

func (s *TestSuite) SeedResidences(t *testing.T, count int) []domain.Residence {
	t.Helper()
	residences := make([]domain.Residence, count)
	for i := 0; i < count; i++ {
		residences[i] = domain.Residence{
			ID:          NewUUID(),
			Name:        "Test Residence " + string(rune('A'+i)),
			Destination: "Test City " + string(rune('A'+i)),
			Description: "A test residence",
			Price:       100 + i*50,
			Popularity:  50 + i*10,
			Status:      "active",
		}
		s.CreateTestResidence(t, &residences[i])
	}
	return residences
}

func (s *TestSuite) GetAccommodationCount(t *testing.T, residenceID string) int64 {
	t.Helper()
	var count int64
	s.DB.Model(&domain.Accommodation{}).Where("residence_id = ?", residenceID).Count(&count)
	return count
}
