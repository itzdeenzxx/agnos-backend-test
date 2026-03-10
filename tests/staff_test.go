package tests

import (
	"errors"
	"testing"
	"time"

	"github.com/agnos-backend/internal/config"
	"github.com/agnos-backend/internal/dto"
	"github.com/agnos-backend/internal/models"
	"github.com/agnos-backend/internal/service"
	"github.com/agnos-backend/internal/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type MockStaffRepository struct {
	mock.Mock
}

func (m *MockStaffRepository) Create(staff *models.Staff) error {
	args := m.Called(staff)
	return args.Error(0)
}

func (m *MockStaffRepository) FindByUsername(username string) (*models.Staff, error) {
	args := m.Called(username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Staff), args.Error(1)
}

func newTestLogger() *zap.Logger {
	logger, _ := zap.NewDevelopment()
	return logger
}

func newTestConfig() *config.Config {
	return &config.Config{
		JWTSecret: "test-secret-key",
	}
}

func TestCreateStaff(t *testing.T) {
	mockRepo := new(MockStaffRepository)
	logger := newTestLogger()
	cfg := newTestConfig()
	svc := service.NewStaffService(mockRepo, cfg, logger)

	req := dto.CreateStaffRequest{
		Username: "testuser",
		Password: "password123",
		Hospital: "hospital-a",
	}

	mockRepo.On("FindByUsername", "testuser").Return(nil, gorm.ErrRecordNotFound).Once()

	mockRepo.On("Create", mock.AnythingOfType("*models.Staff")).
		Run(func(args mock.Arguments) {
			staff := args.Get(0).(*models.Staff)
			staff.ID = uuid.New()
			staff.CreatedAt = time.Now()
		}).
		Return(nil).Once()

	resp, err := svc.CreateStaff(req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "testuser", resp.Username)
	assert.Equal(t, "hospital-a", resp.Hospital)
	assert.NotEmpty(t, resp.ID)

	mockRepo.AssertExpectations(t)
}

func TestLoginSuccess(t *testing.T) {
	mockRepo := new(MockStaffRepository)
	logger := newTestLogger()
	cfg := newTestConfig()
	svc := service.NewStaffService(mockRepo, cfg, logger)

	hashedPassword, _ := utils.HashPassword("password123")

	staff := &models.Staff{
		ID:           uuid.New(),
		Username:     "testuser",
		PasswordHash: hashedPassword,
		Hospital:     "hospital-a",
	}

	mockRepo.On("FindByUsername", "testuser").Return(staff, nil)

	req := dto.LoginRequest{
		Username: "testuser",
		Password: "password123",
		Hospital: "hospital-a",
	}

	resp, err := svc.Login(req)

	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotEmpty(t, resp.Token)

	claims, err := utils.ValidateToken(resp.Token, cfg.JWTSecret)
	assert.NoError(t, err)
	assert.Equal(t, staff.ID.String(), claims.StaffID)
	assert.Equal(t, "hospital-a", claims.Hospital)

	mockRepo.AssertExpectations(t)
}

func TestLoginFailure(t *testing.T) {
	mockRepo := new(MockStaffRepository)
	logger := newTestLogger()
	cfg := newTestConfig()
	svc := service.NewStaffService(mockRepo, cfg, logger)

	t.Run("wrong password", func(t *testing.T) {
		hashedPassword, _ := utils.HashPassword("correctpassword")

		staff := &models.Staff{
			ID:           uuid.New(),
			Username:     "testuser",
			PasswordHash: hashedPassword,
			Hospital:     "hospital-a",
		}

		mockRepo.On("FindByUsername", "testuser").Return(staff, nil)

		req := dto.LoginRequest{
			Username: "testuser",
			Password: "wrongpassword",
			Hospital: "hospital-a",
		}

		resp, err := svc.Login(req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Equal(t, "invalid credentials", err.Error())
	})

	t.Run("user not found", func(t *testing.T) {
		mockRepo2 := new(MockStaffRepository)
		svc2 := service.NewStaffService(mockRepo2, cfg, logger)

		mockRepo2.On("FindByUsername", "nonexistent").Return(nil, gorm.ErrRecordNotFound)

		req := dto.LoginRequest{
			Username: "nonexistent",
			Password: "password123",
			Hospital: "hospital-a",
		}

		resp, err := svc2.Login(req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Equal(t, "invalid credentials", err.Error())

		mockRepo2.AssertExpectations(t)
	})

	t.Run("wrong hospital", func(t *testing.T) {
		mockRepo3 := new(MockStaffRepository)
		svc3 := service.NewStaffService(mockRepo3, cfg, logger)

		hashedPassword, _ := utils.HashPassword("password123")
		staff := &models.Staff{
			ID:           uuid.New(),
			Username:     "testuser2",
			PasswordHash: hashedPassword,
			Hospital:     "hospital-a",
		}

		mockRepo3.On("FindByUsername", "testuser2").Return(staff, nil)

		req := dto.LoginRequest{
			Username: "testuser2",
			Password: "password123",
			Hospital: "hospital-b",
		}

		resp, err := svc3.Login(req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Equal(t, "invalid credentials", err.Error())

		mockRepo3.AssertExpectations(t)
	})
}

func TestCreateStaffDuplicateUsername(t *testing.T) {
	mockRepo := new(MockStaffRepository)
	logger := newTestLogger()
	cfg := newTestConfig()
	svc := service.NewStaffService(mockRepo, cfg, logger)

	existingStaff := &models.Staff{
		ID:       uuid.New(),
		Username: "existinguser",
		Hospital: "hospital-a",
	}

	mockRepo.On("FindByUsername", "existinguser").Return(existingStaff, nil)

	req := dto.CreateStaffRequest{
		Username: "existinguser",
		Password: "password123",
		Hospital: "hospital-a",
	}

	resp, err := svc.CreateStaff(req)

	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Equal(t, "username already exists", err.Error())

	mockRepo.AssertExpectations(t)
}

func TestCreateStaffRepositoryError(t *testing.T) {
	mockRepo := new(MockStaffRepository)
	logger := newTestLogger()
	cfg := newTestConfig()
	svc := service.NewStaffService(mockRepo, cfg, logger)

	mockRepo.On("FindByUsername", "testuser").Return(nil, gorm.ErrRecordNotFound)
	mockRepo.On("Create", mock.AnythingOfType("*models.Staff")).Return(errors.New("db error"))

	req := dto.CreateStaffRequest{
		Username: "testuser",
		Password: "password123",
		Hospital: "hospital-a",
	}

	resp, err := svc.CreateStaff(req)

	assert.Error(t, err)
	assert.Nil(t, resp)

	mockRepo.AssertExpectations(t)
}
