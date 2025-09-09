package services

import (
	"AuthInGo/db/repositories"
	"AuthInGo/dto"
	"AuthInGo/models"
	"AuthInGo/utils"
	"fmt"
)

type UserService interface {
	CreateUser(payload *dto.CreateUserRequestDTO) (*models.User, error)
	GetUserById(id string) (*models.User, error)
	LoginUser(payload *dto.LoginUserRequestDTO) (string, error)
}

type UserServiceImpl struct {
	userRepository repositories.UserRepository
}

func NewUserServiceImpl(_userRepository repositories.UserRepository) UserService {
	return &UserServiceImpl{
		userRepository: _userRepository,
	}
}

func (u *UserServiceImpl) CreateUser(payload *dto.CreateUserRequestDTO) (*models.User, error) {
	// step 1: hashed the password
	hashedPassword, err := utils.HashPassword(payload.Password)

	if err != nil {
		fmt.Println("Error hashing password: ", err)
		return nil, err
	}

	// step 2: call the repo to create user
	user, repoErr := u.userRepository.CreateUser(payload.Username, payload.Email, hashedPassword)

	if repoErr != nil {
		fmt.Println("Error creating user: ", repoErr)
		return nil, repoErr
	}
	// step 3: return the created user
	return user, nil
}

func (u *UserServiceImpl) GetUserById(id string) (*models.User, error) {
	user, err := u.userRepository.GetById(id)

	if err != nil {
		fmt.Println("Error fetching user: ", err)
		return nil, err
	}
	return user, nil
}

func (u *UserServiceImpl) LoginUser(payload *dto.LoginUserRequestDTO) (string, error) {
	// step 1: call repo to get user by email
	user, err := u.userRepository.GetByEmail(payload.Email)
	if err != nil {
		fmt.Println("Error fetching user by email", err)
		return "", err
	}

	// step 2: check if user exist or not, if not exist return error
	if user == nil {
		fmt.Println("No user found with given email")
		return "", fmt.Errorf("no user found with email: %s", payload.Email)
	}

	// step 3: if user exist, check the password
	isPasswordValid := utils.CheckPasswordHash(payload.Password, user.Password)

	if !isPasswordValid {
		fmt.Println("Password does not match")
		return "", nil
	}

	return "", nil
}
