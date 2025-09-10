package services

import (
	"AuthInGo/config/env"
	"AuthInGo/db/repositories"
	"AuthInGo/dto"
	"AuthInGo/models"
	"AuthInGo/utils"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

type UserService interface {
	CreateUser(payload *dto.CreateUserRequestDTO) (*models.User, error)
	GetUserById(id string) (*models.User, error)
	LoginUser(payload *dto.LoginUserRequestDTO) (string, error)
	GetAllUser() ([]*models.User, error)
	DeleteUserById(id string) error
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

	if user == nil {
		fmt.Println("No user found with given user ID")
		return nil, fmt.Errorf("no user found with given user ID: %s", id)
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
		return "", fmt.Errorf("password does not match")
	}

	// step 4: if password is valid, generate jwt token
	jwtPayload := jwt.MapClaims{
		"email": user.Email,
		"id":    user.Id,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtPayload)

	tokenString, err := token.SignedString([]byte(env.GetString("JWT_SECRET", "token")))

	if err != nil {
		fmt.Println("Error signing token: ", err)
		return "", err
	}

	fmt.Println("Token: ", tokenString)

	return tokenString, nil
}

func (u *UserServiceImpl) GetAllUser() ([]*models.User, error) {
	users, err := u.userRepository.GetAll()

	if err != nil {
		fmt.Println("Error fetching users: ", err)
		return nil, err
	}

	if users == nil {
		fmt.Println("No users found")
		return nil, fmt.Errorf("no users found")
	}

	return users, nil
}

func (u *UserServiceImpl) DeleteUserById(id string) error {
	err := u.userRepository.DeleteById(id)

	if err != nil {
		fmt.Println("Error deleting user: ", err)
		return err
	}

	return nil
}
