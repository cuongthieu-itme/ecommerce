package usecase

import (
	"github.com/ecommerce/backend/dto"
	"github.com/ecommerce/backend/repository"
	"github.com/ecommerce/backend/utils"
)

// UserUsecase defines the interface for user use cases
type UserUsecase interface {
	GetByID(id string) (*dto.UserDTO, error)
	Update(id string, req *dto.UpdateUserRequest) (*dto.UserDTO, error)
	List(page, limit int) ([]dto.UserDTO, *utils.PaginationMeta, error)
}

// userUsecase implements UserUsecase
type userUsecase struct {
	userRepo repository.UserRepository
}

// NewUserUsecase creates a new user usecase
func NewUserUsecase(userRepo repository.UserRepository) UserUsecase {
	return &userUsecase{
		userRepo: userRepo,
	}
}

// GetByID gets a user by ID
func (u *userUsecase) GetByID(id string) (*dto.UserDTO, error) {
	user, err := u.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return dto.ToUserDTO(user), nil
}

// Update updates a user
func (u *userUsecase) Update(id string, req *dto.UpdateUserRequest) (*dto.UserDTO, error) {
	user, err := u.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Update fields
	if req.Name != "" {
		user.Name = req.Name
	}

	if err := u.userRepo.Update(user); err != nil {
		return nil, err
	}

	return dto.ToUserDTO(user), nil
}

// List lists all users with pagination
func (u *userUsecase) List(page, limit int) ([]dto.UserDTO, *utils.PaginationMeta, error) {
	offset := (page - 1) * limit
	users, total, err := u.userRepo.List(offset, limit)
	if err != nil {
		return nil, nil, err
	}

	return dto.ToUserDTOList(users), utils.NewPaginationMeta(total, page, limit), nil
}
