package repository

import (
	"database/sql"
	"go-echo-google-social-login/config"
)

func UpsertUser(provider, providerID, email, name, picture string) (int64, error) {

	var id int64
	err := config.DB.QueryRow("SELECT id from users where provider=$1 AND provider_id=$2", provider, providerID).Scan(&id)

	if err != nil && err != sql.ErrNoRows {
		return 0, err

	}

	if err == sql.ErrNoRows {
		err = config.DB.QueryRow(
			`INSERT INTO users (provider, provider_id, email, name, picture, created_at, updated_at)
            VALUES ($1,$2,$3,$4,$5,now(),now()) RETURNING id`,
			provider, providerID, email, name, picture,
		).Scan(&id)
		return id, err
	}

	_, err = config.DB.Exec(
		`UPDATE users SET email=$1, name=$2, picture=$3, updated_at=now() WHERE id=$4`,
		email, name, picture, id,
	)
	return id, err

}
