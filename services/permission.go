package services

import (
	"AuthInGo/db/repositories"
	"AuthInGo/dto"
	"AuthInGo/models"
)

type PermissionService interface {
	GetAllPermission() ([]*models.Permission, error)
	GetPermissionById(id string) (*models.Permission, error)
	GetPermissionByName(name string) (*models.Permission, error)
	CreatePermission(permission *dto.CreatePermissionRequestDTO) (*models.Permission, error)
	UpdatePermission(id string, permission *dto.UpdatePermissionRequestDTO) (*models.Permission, error)
	DeletePermissionById(id string) error
}

type PermissionServiceImpl struct {
	permissionRepository repositories.PermissionRepository
}

func NewPermissionServiceImpl(_permissionRepository repositories.PermissionRepository) PermissionService {
	return &PermissionServiceImpl{
		permissionRepository: _permissionRepository,
	}
}

func (p *PermissionServiceImpl) GetAllPermission() ([]*models.Permission, error) {
	return p.permissionRepository.GetAllPermissions()
}

func (p *PermissionServiceImpl) GetPermissionById(id string) (*models.Permission, error) {
	return p.permissionRepository.GetPermissionById(id)
}

func (p *PermissionServiceImpl) GetPermissionByName(name string) (*models.Permission, error) {
	return p.permissionRepository.GetPermissionByName(name)
}

func (p *PermissionServiceImpl) CreatePermission(permission *dto.CreatePermissionRequestDTO) (*models.Permission, error) {
	return p.permissionRepository.CreatePermission(permission.Name, permission.Description, permission.Resource, permission.Action)
}

func (p *PermissionServiceImpl) UpdatePermission(id string, permission *dto.UpdatePermissionRequestDTO) (*models.Permission, error) {
	return p.permissionRepository.UpdatePermissionById(id, permission.Name, permission.Description, permission.Resource, permission.Action)
}

func (p *PermissionServiceImpl) DeletePermissionById(id string) error {
	return p.permissionRepository.DeletePermissionById(id)
}
