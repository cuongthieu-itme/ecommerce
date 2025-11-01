package usecase_test

import (
	"testing"
	"time"

	"github.com/ecommerce/backend/domain"
	"github.com/ecommerce/backend/dto"
	"github.com/ecommerce/backend/usecase"
	"github.com/ecommerce/backend/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository is a mock implementation of UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(user *domain.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) FindByID(id string) (*domain.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmail(email string) (*domain.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) Update(user *domain.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(id string) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockUserRepository) List(offset, limit int) ([]domain.User, int64, error) {
	args := m.Called(offset, limit)
	return args.Get(0).([]domain.User), args.Get(1).(int64), args.Error(2)
}

func TestAuthUsecase_Register(t *testing.T) {
	mockRepo := new(MockUserRepository)
	jwtManager := utils.NewJWTManager("test-secret", 15*time.Minute, 24*time.Hour)
	authUsecase := usecase.NewAuthUsecase(mockRepo, jwtManager)

	t.Run("Success", func(t *testing.T) {
		req := &dto.RegisterRequest{
			Name:     "Test User",
			Email:    "test@example.com",
			Password: "password123",
		}

		// Mock: user doesn't exist
		mockRepo.On("FindByEmail", req.Email).Return(nil, domain.ErrUserNotFound).Once()
		// Mock: create user succeeds
		mockRepo.On("Create", mock.AnythingOfType("*domain.User")).Return(nil).Once()

		result, err := authUsecase.Register(req)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.NotEmpty(t, result.AccessToken)
		assert.NotEmpty(t, result.RefreshToken)
		assert.Equal(t, "Bearer", result.TokenType)
		assert.Equal(t, req.Email, result.User.Email)
		assert.Equal(t, req.Name, result.User.Name)
		mockRepo.AssertExpectations(t)
	})

	t.Run("User Already Exists", func(t *testing.T) {
		req := &dto.RegisterRequest{
			Name:     "Test User",
			Email:    "existing@example.com",
			Password: "password123",
		}

		existingUser := &domain.User{
			ID:    "123",
			Email: req.Email,
		}

		mockRepo.On("FindByEmail", req.Email).Return(existingUser, nil).Once()

		result, err := authUsecase.Register(req)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Equal(t, domain.ErrUserAlreadyExists, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestAuthUsecase_Login(t *testing.T) {
	mockRepo := new(MockUserRepository)
	jwtManager := utils.NewJWTManager("test-secret", 15*time.Minute, 24*time.Hour)
	authUsecase := usecase.NewAuthUsecase(mockRepo, jwtManager)

	t.Run("Success", func(t *testing.T) {
		req := &dto.LoginRequest{
			Email:    "test@example.com",
			Password: "password123",
		}

		user := &domain.User{
			ID:    "123",
			Email: req.Email,
			Name:  "Test User",
			Role:  domain.RoleUser,
		}
		user.HashPassword(req.Password)

		mockRepo.On("FindByEmail", req.Email).Return(user, nil).Once()

		result, err := authUsecase.Login(req)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.NotEmpty(t, result.AccessToken)
		assert.NotEmpty(t, result.RefreshToken)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Invalid Credentials - User Not Found", func(t *testing.T) {
		req := &dto.LoginRequest{
			Email:    "notfound@example.com",
			Password: "password123",
		}

		mockRepo.On("FindByEmail", req.Email).Return(nil, domain.ErrUserNotFound).Once()

		result, err := authUsecase.Login(req)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Equal(t, domain.ErrInvalidCredentials, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Invalid Credentials - Wrong Password", func(t *testing.T) {
		req := &dto.LoginRequest{
			Email:    "test@example.com",
			Password: "wrongpassword",
		}

		user := &domain.User{
			ID:    "123",
			Email: req.Email,
			Name:  "Test User",
		}
		user.HashPassword("correctpassword")

		mockRepo.On("FindByEmail", req.Email).Return(user, nil).Once()

		result, err := authUsecase.Login(req)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Equal(t, domain.ErrInvalidCredentials, err)
		mockRepo.AssertExpectations(t)
	})
}
