package user

import "github.com/fatawaimamalmuftin/koda-b8-db2/config"

func Create(user User) error {

	query := `
	INSERT INTO users
	(
		full_name,
		username,
		email,
		password_hash,
		role_id
	)
	VALUES
	($1,$2,$3,$4,$5)
	`

	_, err := config.DB.Exec(
		query,
		user.FullName,
		user.Username,
		user.Email,
		user.PasswordHash,
		user.RoleID,
	)

	return err
}

func FindByUsername(username string) (User, error) {

	var user User

	query := `
	SELECT
		id,
		full_name,
		username,
		email,
		password_hash,
		role_id,
		is_active,
		created_at,
		updated_at
	FROM users
	WHERE username = $1
	`

	err := config.DB.QueryRow(query, username).Scan(
		&user.ID,
		&user.FullName,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.RoleID,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	return user, err
}
