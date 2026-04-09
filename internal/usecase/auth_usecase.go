package usecase

import (
	"errors"

	"github.com/burakorkmez/react_go_tutorial/internal/repository"
	"github.com/burakorkmez/react_go_tutorial/internal/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)


type AuthUsecase struct {
	Repo *repository.AuthRepository
}

func (u *AuthUsecase) Login(email, password string) (string, error) {

	user, err := u.Repo.GetUserByEmail(email)

	if err != nil {
		return "", err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)

	if err != nil {
		return "", errors.New("invalid credentials")
	}

	token, err := jwt.GenerateToken(user.Id, user.Email)

	if err != nil {
		return "", err
	}

	return token, nil
}


func (u *AuthUsecase) Register(username, email, password string) error {

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	return u.Repo.CreateUser(username, email, string(hash))
}