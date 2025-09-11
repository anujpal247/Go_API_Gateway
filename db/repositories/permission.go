package repositories

import (
	"AuthInGo/models"
	"database/sql"
	"fmt"
	"strconv"
)

type PermissionRepository interface {
	GetAllPermissions() ([]*models.Permission, error)
	GetPermissionById(id string) (*models.Permission, error)
	GetPermissionByName(name string) (*models.Permission, error)
	CreatePermission(name string, description string, resource string, action string) (*models.Permission, error)
	DeletePermissionById(id string) error
	UpdatePermissionById(id string, name string, description string, resource string, action string) (*models.Permission, error)
}

type PermissionRepositoryImpl struct {
	db *sql.DB
}

func NewPermissionRepositoryImpl(_db *sql.DB) PermissionRepository {
	return &PermissionRepositoryImpl{
		db: _db,
	}
}

func (p *PermissionRepositoryImpl) GetAllPermissions() ([]*models.Permission, error) {
	query := "SELECT id, name, description, resource, action, created_at, updated_at FROM permissions"
	rows, err := p.db.Query(query)

	if err != nil {
		fmt.Println("Error fetching permissions")
		return nil, err
	}

	defer rows.Close() // Ensure rows are closed after processing

	var permissions []*models.Permission
	for rows.Next() {
		permission := &models.Permission{}

		err := rows.Scan(&permission.Id, &permission.Name, &permission.Description, &permission.Resource, &permission.Action, &permission.CreatedAt, &permission.UpdatedAt)

		if err != nil {
			fmt.Println("Error scanning permission", err)
			return nil, err
		}

		permissions = append(permissions, permission)

	}

	rowsErr := rows.Err()
	if rowsErr != nil {
		fmt.Println("Error with rows", rowsErr)
		return nil, rowsErr
	}

	return permissions, nil
}

func (p *PermissionRepositoryImpl) GetPermissionById(id string) (*models.Permission, error) {
	query := "SELECT id, name, description, resource, action, created_at, updated_at FROM permissions WHERE id = ?"

	row := p.db.QueryRow(query, id)

	permission := &models.Permission{}

	err := row.Scan(&permission.Id, &permission.Name, &permission.Description, &permission.Resource, &permission.Action, &permission.CreatedAt, &permission.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("No permission found with given permission ID")
			return nil, err
		} else {
			fmt.Println("Error scaning permission: ", err)
			return nil, err
		}
	}

	return permission, nil
}

func (p *PermissionRepositoryImpl) GetPermissionByName(name string) (*models.Permission, error) {
	query := "SELECT id, name, description, resource, action, created_at, updated_at FROM permissions WHERE name = ?"

	row := p.db.QueryRow(query, name)

	permission := &models.Permission{}

	err := row.Scan(&permission.Id, &permission.Name, &permission.Description, &permission.Resource, &permission.Action, &permission.CreatedAt, &permission.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("No permission found with given permission name")
			return nil, err
		} else {
			fmt.Println("Error scaning permission: ", err)
			return nil, err
		}
	}

	return permission, nil
}

func (p *PermissionRepositoryImpl) CreatePermission(name string, description string, resource string, action string) (*models.Permission, error) {
	query := "INSERT INTO permissions(name, description, resource, action) VALUES (?, ?, ?, ?)"

	result, err := p.db.Exec(query, name, description, resource, action)

	if err != nil {
		fmt.Println("Error creating permission: ", err)
		return nil, err
	}

	lastInsertId, rowErr := result.LastInsertId()
	if rowErr != nil {
		fmt.Println("Error getting last inser Id: ", rowErr)
		return nil, rowErr
	}

	permission := &models.Permission{
		Id:          lastInsertId,
		Name:        name,
		Description: description,
		Resource:    resource,
		Action:      action,
	}
	return permission, nil
}

func (p *PermissionRepositoryImpl) DeletePermissionById(id string) error {
	query := "DELETE FROM permissions WHERE id = ?"

	result, err := p.db.Exec(query, id)

	if err != nil {
		fmt.Println("Error deleting permission: ", err)
		return err
	}

	rowsAffeced, rowErr := result.RowsAffected()
	if rowErr != nil {
		fmt.Println("Error getting rows affected: ", rowErr)
		return rowErr
	}

	if rowsAffeced == 0 {
		fmt.Println("No rows were affected, permission not deleted")
		return nil
	}

	fmt.Println("Permission deleted successfully, rows affected: ", rowsAffeced)
	return nil
}

func (p *PermissionRepositoryImpl) UpdatePermissionById(id string, name string, description string, resource string, action string) (*models.Permission, error) {
	query := "UPDATE permissions SET name = ?, description = ?, resource = ?, action = ? WHERE id = ?"

	result, err := p.db.Exec(query, name, description, resource, action, id)

	if err != nil {
		fmt.Println("Error updating permission: ", err)
		return nil, err
	}

	rowsAffeced, rowErr := result.RowsAffected()

	if rowErr != nil {
		fmt.Println("Error getting rows affected: ", rowErr)
		return nil, rowErr
	}

	if rowsAffeced == 0 {
		fmt.Println("No rows were affected, permission not updated")
		return nil, nil
	}

	i64, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		fmt.Println("Error parsing id: ", err)
		return nil, err
	}

	permission := &models.Permission{
		Id:          i64,
		Name:        name,
		Description: description,
		Resource:    resource,
		Action:      action,
	}

	fmt.Println("Permission updated successfully, rows affected: ", rowsAffeced)
	return permission, nil
}
