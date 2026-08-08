package auth

import (
	"errors"

	"go-fiber-api/internal/user"
	pkgJwt "go-fiber-api/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Register(req RegisterDTO) (*AuthResponseDTO, error)
	Login(req LoginDTO) (*AuthResponseDTO, error)
	GetProfile(userID uint) (*user.UserResponseDTO, error)
}

type service struct {
	repo       Repository
	jwtManager *pkgJwt.JWTManager
}

func NewService(repo Repository, jwtManager *pkgJwt.JWTManager) Service {
	return &service{
		repo:       repo,
		jwtManager: jwtManager,
	}
}

func (s *service) Register(req RegisterDTO) (*AuthResponseDTO, error) {
	existingUsername, _ := s.repo.FindByUsername(req.Username)
	if existingUsername != nil {
		return nil, errors.New("user with this username already exists")
	}

	existingEmail, _ := s.repo.FindByEmail(req.Email)
	if existingEmail != nil {
		return nil, errors.New("user with this email already exists")
	}

	roleID := req.RoleID
	if roleID == 0 {
		defaultRole, err := s.repo.FindDefaultRole()
		if err != nil {
			return nil, errors.New("failed to find default role for registration")
		}
		roleID = defaultRole.ID
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	u := user.User{
		Name:     req.Name,
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		RoleID:   roleID,
	}

	if err := s.repo.CreateUser(&u); err != nil {
		return nil, err
	}

	fetchedUser, err := s.repo.FindByID(u.ID)
	if err != nil {
		fetchedUser = &u
	}

	token, err := s.jwtManager.GenerateToken(fetchedUser.ID, fetchedUser.Email, fetchedUser.RoleID)
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	userRes := user.ToUserResponse(fetchedUser)
	return &AuthResponseDTO{
		Token: token,
		User:  userRes,
	}, nil
}

func (s *service) Login(req LoginDTO) (*AuthResponseDTO, error) {
	u, err := s.repo.FindByUsername(req.Username)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid username or password")
	}

	token, err := s.jwtManager.GenerateToken(u.ID, u.Email, u.RoleID)
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	userRes := user.ToUserResponse(u)
	return &AuthResponseDTO{
		Token: token,
		User:  userRes,
	}, nil
}

func (s *service) GetProfile(userID uint) (*user.UserResponseDTO, error) {
	u, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	res := user.ToUserResponse(u)
	return &res, nil
}
