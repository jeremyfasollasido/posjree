package service

import (
	"posjree/internal/model"
	"posjree/internal/repository"
	"posjree/pkg/utils"
)

type UserService struct {
	userRepository repository.UserRepository
}

func NewUserService(userRepository repository.UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

func (s *UserService) RegisterUser(user model.User) (model.User, error) {
	//1. Hash the user's password before saving to the database
	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return user, err
	}
	user.Password = hashedPassword

	//2. Save the user to the database
	err = s.userRepository.Create(&user)
	return user, err
}
