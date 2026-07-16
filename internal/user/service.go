package user

import "golang.org/x/crypto/bcrypt"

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

	return Create(user)
}
