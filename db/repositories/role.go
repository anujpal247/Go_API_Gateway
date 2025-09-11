package repositories

import (
	"AuthInGo/models"
	"database/sql"
	"fmt"
)

type RoleRepository interface {
	GetAllRoles() ([]*models.Role, error)
	GetRoleById(id string) (*models.Role, error)
	GetRoleByName(name string) (*models.Role, error)
	CreateRole(name string, description string) (*models.Role, error)
	DeleteRoleById(id string) error
	UpdateRoleById(id string, name string, description string) (*models.Role, error)
}

type RoleRepositoryImpl struct {
	db *sql.DB
}

func NewRoleRepositoryImpl(_db *sql.DB) RoleRepository {
	return &RoleRepositoryImpl{
		db: _db,
	}
}

func (r *RoleRepositoryImpl) GetAllRoles() ([]*models.Role, error) {
	query := "SELECT id, name, description, created_at, updated_at FROM roles"

	rows, err := r.db.Query(query)

	if err != nil {
		fmt.Println("Error fetching user")
		return nil, err
	}

	defer rows.Close() // Ensure rows are closed after processing

	var roles []*models.Role
	for rows.Next() {
		role := &models.Role{}

		err := rows.Scan(&role.Id, &role.Name, &role.Description, &role.CreatedAt, &role.UpdatedAt)

		if err != nil {
			fmt.Println("Error scanning user", err)
			return nil, err
		}

		roles = append(roles, role)
	}

	rowsErr := rows.Err()
	if rowsErr != nil {
		fmt.Println("Error with rows", rowsErr)
		return nil, rowsErr
	}

	return roles, nil
}

func (r *RoleRepositoryImpl) GetRoleById(id string) (*models.Role, error) {
	query := "SELECT id, name, description, created_at, updated_at FROM roles WHERE id = ?"

	row := r.db.QueryRow(query, id)

	role := &models.Role{}

	err := row.Scan(&role.Id, &role.Name, &role.Description, &role.CreatedAt, &role.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("No user found with given user ID")
			return nil, err
		} else {
			fmt.Println("Error scaning user: ", err)
			return nil, err
		}
	}

	return role, nil
}

func (r *RoleRepositoryImpl) GetRoleByName(name string) (*models.Role, error) {
	query := "SELECT id, name, description, created_at, updated_at FROM roles WHERE name = ?"

	row := r.db.QueryRow(query, name)

	role := &models.Role{}

	err := row.Scan(&role.Id, &role.Name, &role.Description, &role.CreatedAt, &role.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("No user found with given user ID")
			return nil, err
		} else {
			fmt.Println("Error scaning user: ", err)
			return nil, err
		}
	}
	return role, nil
}

func (r *RoleRepositoryImpl) CreateRole(name string, description string) (*models.Role, error) {
	query := "INSERT INTO roles(name, description) VALUES (?, ?)"

	result, err := r.db.Exec(query, name, description)

	if err != nil {
		fmt.Println("Error creating user: ", err)
		return nil, err
	}

	lastInsertId, rowErr := result.LastInsertId()
	if rowErr != nil {
		fmt.Println("Error getting last inser Id: ", rowErr)
		return nil, rowErr
	}

	role := &models.Role{
		Id:          lastInsertId,
		Name:        name,
		Description: description,
	}

	return role, nil
}

func (r *RoleRepositoryImpl) DeleteRoleById(id string) error {
	query := "DELETE FROM roles WHERE id = ?"

	result, err := r.db.Exec(query, id)

	if err != nil {
		fmt.Println("Error deleting user: ", err)
		return err
	}

	rowsAffeced, rowErr := result.RowsAffected()
	if rowErr != nil {
		fmt.Println("Error getting rows affected: ", rowErr)
		return rowErr
	}

	if rowsAffeced == 0 {
		fmt.Println("No rows were affected, user not deleted")
		return nil
	}

	fmt.Println("User deleted successfully, rows affected: ", rowsAffeced)
	return nil
}

func (r *RoleRepositoryImpl) UpdateRoleById(id string, name string, description string) (*models.Role, error) {
	query := "UPDATE roles SET name = ?, description = ? WHERE id = ?"

	result, err := r.db.Exec(query, name, description, id)

	if err != nil {
		fmt.Println("Error updating role: ", err)
		return nil, err
	}

	rowsAffeced, rowErr := result.RowsAffected()

	if rowErr != nil {
		fmt.Println("Error getting rows affected: ", rowErr)
		return nil, rowErr
	}

	if rowsAffeced == 0 {
		fmt.Println("No rows were affected, role not updated")
		return nil, nil
	}

	role, err := r.GetRoleById(id)
	if err != nil {
		fmt.Println("Error fetching role: ", err)
		return nil, err
	}

	fmt.Println("Role updated successfully, rows affected: ", rowsAffeced)
	return role, nil

}
