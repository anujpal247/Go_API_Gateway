package services

import "AuthInGo/db/repositories"

type UserService interface {
	CreateUser() error
}

type UserServiceImpl struct {
	userRepository repositories.UserRepository
}

func NewUserServiceImpl(_userRepository repositories.UserRepository) UserService {
	return &UserServiceImpl{
		userRepository: _userRepository,
	}
}

func (s *UserServiceImpl) CreateUser() error {
	return nil
}
