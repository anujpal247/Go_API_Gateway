package services

import (
	"AuthInGo/db/repositories"
	"AuthInGo/dto"
	"AuthInGo/models"
	"fmt"
)

type RoleService interface {
	CreateRole(payload *dto.CreateRoleRequestDTO) (*models.Role, error)
	GetRoleById(id string) (*models.Role, error)
	GetRoleByName(name string) (*models.Role, error)
	GetAllRole() ([]*models.Role, error)
	DeleteRoleById(id string) error
	UpdateRoleById(id string, payload *dto.UpdateRoleRequestDTO) (*models.Role, error)
}

type RoleServiceImpl struct {
	roleRepository repositories.RoleRepository
}

func NewRoleServiceImpl(roleRepository repositories.RoleRepository) RoleService {
	return &RoleServiceImpl{
		roleRepository: roleRepository,
	}
}

func (u *RoleServiceImpl) CreateRole(payload *dto.CreateRoleRequestDTO) (*models.Role, error) {
	role, err := u.roleRepository.CreateRole(payload.Name, payload.Description)

	if err != nil {
		fmt.Println("Error creating role: ", err)
		return nil, err
	}
	return role, nil
}

func (u *RoleServiceImpl) GetRoleById(id string) (*models.Role, error) {
	role, err := u.roleRepository.GetRoleById(id)
	if err != nil {
		fmt.Println("Error fetching role: ", err)
		return nil, err
	}
	return role, nil
}

func (u *RoleServiceImpl) GetRoleByName(name string) (*models.Role, error) {
	role, err := u.roleRepository.GetRoleByName(name)

	if err != nil {
		fmt.Println("Error fetching role: ", err)
		return nil, err
	}

	return role, nil
}

func (u *RoleServiceImpl) GetAllRole() ([]*models.Role, error) {
	roles, err := u.roleRepository.GetAllRoles()

	if err != nil {
		fmt.Println("Error fetching roles: ", err)
		return nil, err
	}

	return roles, nil
}

func (u *RoleServiceImpl) DeleteRoleById(id string) error {
	err := u.roleRepository.DeleteRoleById(id)

	if err != nil {
		fmt.Println("Error deleting role: ", err)
		return err
	}

	return nil
}

func (u *RoleServiceImpl) UpdateRoleById(id string, payload *dto.UpdateRoleRequestDTO) (*models.Role, error) {
	role, err := u.roleRepository.UpdateRoleById(id, payload.Name, payload.Description)

	if err != nil {
		fmt.Println("Error updating role: ", err)
		return nil, err
	}

	return role, nil
}
