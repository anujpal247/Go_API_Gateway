package repositories

import (
	"AuthInGo/models"
	"database/sql"
	"fmt"
)

type UserRepository interface {
	CreateUser(username string, email string, hashedPassword string) (*models.User, error)
	GetById(id string) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	GetAll() ([]*models.User, error)
	DeleteById(id string) error
}

type UserRepositoryImpl struct {
	db *sql.DB
}

func NewUserRepositoryImpl(_db *sql.DB) UserRepository {
	return &UserRepositoryImpl{
		db: _db,
	}
}

func (u *UserRepositoryImpl) CreateUser(username string, email string, hashedPassword string) (*models.User, error) {
	query := "INSERT INTO users(username, email, password) VALUES (?, ?, ?)"
	result, err := u.db.Exec(query, username, email, hashedPassword)

	if err != nil {
		fmt.Println("Error creating user: ", err)
		return nil, err
	}

	lastInsertId, rowErr := result.LastInsertId()
	if rowErr != nil {
		fmt.Println("Error getting last inser Id: ", rowErr)
		return nil, rowErr
	}

	user := &models.User{
		Id:       lastInsertId,
		Username: username,
		Email:    email,
	}

	return user, nil
}

func (u *UserRepositoryImpl) GetById(id string) (*models.User, error) {
	query := "SELECT id, username, email, created_at, updated_at FROM users WHERE id = ?"
	row := u.db.QueryRow(query, id)
	user := &models.User{}

	err := row.Scan(&user.Id, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("No user found with given user ID")
			return nil, err
		} else {
			fmt.Println("Error scaning user ", err)
			return nil, err
		}
	}

	return user, nil
}

func (u *UserRepositoryImpl) GetByEmail(email string) (*models.User, error) {
	query := "SELECT id, email, password FROM users WHERE email = ?"

	row := u.db.QueryRow(query, email)

	user := &models.User{}
	err := row.Scan(&user.Id, &user.Email, &user.Password) // hashed password

	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("No user found with the given mail")
			return nil, err
		} else {
			fmt.Println("Error scaning user: ", err)
			return nil, err
		}
	}
	return user, nil
}

func (u *UserRepositoryImpl) GetAll() ([]*models.User, error) {
	query := "SELECT id, username, email, created_at, updated_at FROM users"
	rows, err := u.db.Query(query)

	if err != nil {
		fmt.Println("Error fetching user")
		return nil, err
	}

	defer rows.Close() // Ensure rows are closed after processing

	var users []*models.User
	for rows.Next() {
		user := &models.User{}

		err := rows.Scan(&user.Id, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt)

		if err != nil {
			fmt.Println("Error scanning user", err)
			return nil, err
		}
		users = append(users, user)
	}

	rowsErr := rows.Err()
	if rowsErr != nil {
		fmt.Println("Error with rows", rowsErr)
		return nil, rowsErr
	}

	return users, nil
}

func (u *UserRepositoryImpl) DeleteById(id string) error {
	query := "DELETE FROM users WHERE id = ?"
	result, err := u.db.Exec(query, id)
	fmt.Println("result: ", result)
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
