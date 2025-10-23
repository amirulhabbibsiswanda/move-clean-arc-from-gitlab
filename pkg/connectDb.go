package pkg

import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func ConnectDB() (*sql.DB, error) {
	db, err := sql.Open("pgx", "postgres://scarlet:scarlet@postgres_library_service:5432/library_api_db")
	if err != nil {
		return nil, err
	}

	// fmt.Println(dbUrl)

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}
