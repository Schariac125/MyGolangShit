package service

import (
	"errors"
	"lab3/internal/entity"
	"lab3/internal/repository"
	"lab3/pkg/middlewares"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo      repository.UserRepository
	jwtSecret string
	jwtExpire int
}

func NewUserService(repo repository.UserRepository, secret string, expire int) *UserService {
	return &UserService{
		repo:      repo,
		jwtSecret: secret,
		jwtExpire: expire,
	}
}

func (s *UserService) RegisterUser(username, password string) (*entity.User, error) {
	existingUser, err := s.repo.FindByUsername(username)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("username already exists")
	}
	hashpassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &entity.User{
		Username: username,
		Password: string(hashpassword),
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) LoginUser(username, password string) (string, *entity.User, error) {
	user, err := s.repo.FindByUsername(username)
	if err != nil {
		return "", nil, err
	}
	if user == nil {
		return "", nil, errors.New("user not found")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, errors.New("invalid password")
	}
	token, err := middlewares.GenerateToken(user.ID, user.Username)
	if err != nil {
		return "", nil, err
	}
	return token, user, nil
}
