package role

import (
	"errors"
)

type Service interface {
	CreateRole(req CreateRoleDTO) (*RoleResponseDTO, error)
	GetRoles() ([]RoleResponseDTO, error)
	GetRoleByID(id uint) (*RoleResponseDTO, error)
	UpdateRole(id uint, req UpdateRoleDTO) (*RoleResponseDTO, error)
	DeleteRole(id uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateRole(req CreateRoleDTO) (*RoleResponseDTO, error) {
	existing, _ := s.repo.FindByName(req.Name)
	if existing != nil {
		return nil, errors.New("role with this name already exists")
	}

	role := Role{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.repo.Create(&role); err != nil {
		return nil, err
	}

	res := ToRoleResponse(&role)
	return &res, nil
}

func (s *service) GetRoles() ([]RoleResponseDTO, error) {
	roles, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	var res []RoleResponseDTO
	for _, r := range roles {
		res = append(res, ToRoleResponse(&r))
	}
	return res, nil
}

func (s *service) GetRoleByID(id uint) (*RoleResponseDTO, error) {
	role, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("role not found")
	}

	res := ToRoleResponse(role)
	return &res, nil
}

func (s *service) UpdateRole(id uint, req UpdateRoleDTO) (*RoleResponseDTO, error) {
	role, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("role not found")
	}

	if req.Name != "" {
		role.Name = req.Name
	}
	role.Description = req.Description

	if err := s.repo.Update(role); err != nil {
		return nil, err
	}

	res := ToRoleResponse(role)
	return &res, nil
}

func (s *service) DeleteRole(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("role not found")
	}
	return s.repo.Delete(id)
}
