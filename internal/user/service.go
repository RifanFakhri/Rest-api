package user

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	CreateUser(req CreateUserDTO) (*UserResponseDTO, error)
	GetUsers() ([]UserResponseDTO, error)
	GetUserByID(id uint) (*UserResponseDTO, error)
	UpdateUser(id uint, req UpdateUserDTO) (*UserResponseDTO, error)
	DeleteUser(id uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateUser(req CreateUserDTO) (*UserResponseDTO, error) {
	existingUsername, _ := s.repo.FindByUsername(req.Username)
	if existingUsername != nil {
		return nil, errors.New("user with this username already exists")
	}

	existingEmail, _ := s.repo.FindByEmail(req.Email)
	if existingEmail != nil {
		return nil, errors.New("user with this email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	user := User{
		Name:     req.Name,
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		RoleID:   req.RoleID,
	}

	if err := s.repo.Create(&user); err != nil {
		return nil, err
	}

	createdUser, err := s.repo.FindByID(user.ID)
	if err != nil {
		res := ToUserResponse(&user)
		return &res, nil
	}

	res := ToUserResponse(createdUser)
	return &res, nil
}

func (s *service) GetUsers() ([]UserResponseDTO, error) {
	users, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	var res []UserResponseDTO
	for _, u := range users {
		res = append(res, ToUserResponse(&u))
	}
	return res, nil
}

func (s *service) GetUserByID(id uint) (*UserResponseDTO, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	res := ToUserResponse(user)
	return &res, nil
}

func (s *service) UpdateUser(id uint, req UpdateUserDTO) (*UserResponseDTO, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Username != "" && req.Username != user.Username {
		existing, _ := s.repo.FindByUsername(req.Username)
		if existing != nil {
			return nil, errors.New("username is already taken")
		}
		user.Username = req.Username
	}
	if req.Email != "" && req.Email != user.Email {
		existing, _ := s.repo.FindByEmail(req.Email)
		if existing != nil {
			return nil, errors.New("email is already taken")
		}
		user.Email = req.Email
	}
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, errors.New("failed to hash password")
		}
		user.Password = string(hashedPassword)
	}
	if req.RoleID != 0 {
		user.RoleID = req.RoleID
	}

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	updatedUser, err := s.repo.FindByID(user.ID)
	if err != nil {
		res := ToUserResponse(user)
		return &res, nil
	}

	res := ToUserResponse(updatedUser)
	return &res, nil
}

func (s *service) DeleteUser(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("user not found")
	}
	return s.repo.Delete(id)
}
