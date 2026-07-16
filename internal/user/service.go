package user

import (
	"errors"

	"github.com/fatawaimamalmuftin/koda-b8-db2/internal/session"
	"github.com/fatawaimamalmuftin/koda-b8-db2/internal/wallet"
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
	user.RoleID = 2

	userID, err := Create(user)

	if err != nil {
		return err
	}

	w := wallet.Wallet{
		WalletNumber: wallet.GenerateWalletNumber(userID),
		UserID:       userID,
		Balance:      0,
	}

	err = wallet.Create(w)

	if err != nil {
		return err
	}

	return nil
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
