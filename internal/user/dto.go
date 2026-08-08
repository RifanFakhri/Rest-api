package user

import (
	"time"

	"go-fiber-api/internal/role"
)

type CreateUserDTO struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Username string `json:"username" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	RoleID   uint   `json:"role_id" validate:"required"`
}

type UpdateUserDTO struct {
	Name     string `json:"name" validate:"omitempty,min=2,max=100"`
	Username string `json:"username" validate:"omitempty,min=3,max=50"`
	Email    string `json:"email" validate:"omitempty,email"`
	Password string `json:"password" validate:"omitempty,min=6"`
	RoleID   uint   `json:"role_id" validate:"omitempty"`
}

type UserResponseDTO struct {
	ID        uint                 `json:"id"`
	Name      string               `json:"name"`
	Username  string               `json:"username"`
	Email     string               `json:"email"`
	RoleID    uint                 `json:"role_id"`
	Role      *role.RoleResponseDTO `json:"role,omitempty"`
	CreatedAt time.Time            `json:"created_at"`
	UpdatedAt time.Time            `json:"updated_at"`
}

func ToUserResponse(u *User) UserResponseDTO {
	res := UserResponseDTO{
		ID:        u.ID,
		Name:      u.Name,
		Username:  u.Username,
		Email:     u.Email,
		RoleID:    u.RoleID,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}

	if u.Role.ID != 0 {
		roleRes := role.ToRoleResponse(&u.Role)
		res.Role = &roleRes
	}

	return res
}
