package repository

import (
	"database/sql"

	"github.com/burakorkmez/react_go_tutorial/internal/domain"
)

type AuthRepository struct {
	DB *sql.DB
}

func (r *AuthRepository) GetUserByEmail(email string) (*domain.User, error) {

	query := `SELECT Id,Username,Email,PasswordHash,Role,IsActive 
	          FROM Users WHERE Email=@p1`

	row := r.DB.QueryRow(query, email)

	var user domain.User

	err := row.Scan(
		&user.Id,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.IsActive,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *AuthRepository) CreateUser(username, email, password string) error {

	query := `
	INSERT INTO Users (Username, Email, PasswordHash, Role)
	VALUES (@p1, @p2, @p3, 'User')
	`

	_, err := r.DB.Exec(query, username, email, password)

	return err
}