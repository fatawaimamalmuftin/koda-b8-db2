package user

import (
	"errors"

	"github.com/fatawaimamalmuftin/koda-b8-db2/internal/session"
	"golang.org/x/crypto/bcrypt"
)

func Register(user User) error {

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(user.PasswordHash),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return err
	}

	user.PasswordHash = string(hash)

	// Role Customer
	user.RoleID = 2

	return Create(user)
}

func Login(username string, password string) error {

	user, err := FindByUsername(username)

	if err != nil {
		return errors.New("username tidak ditemukan")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)

	if err != nil {
		return errors.New("password salah")
	}

	session.Current = session.Session{
		ID:       user.ID,
		Username: user.Username,
		RoleID:   user.RoleID,
		IsLogin:  true,
	}

	return nil
}
