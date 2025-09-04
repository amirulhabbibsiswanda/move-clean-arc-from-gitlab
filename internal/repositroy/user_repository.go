package repositroy

import (
	"database/sql"
	"fmt"
	"library-api/entities"
)

type UserRepository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (ur *UserRepository) CheckDuplicateUser(name string) (bool, error) {
	sql := `
			select id, name
			from users
			where name = $1;`
	// var user entities.User
	// ur.DB.QueryRow(sql, name).Scan(&user.Id, &user.Name)
	// fmt.Println(user)
	// res := ur.DB.QueryRow(sql, name)
	// fmt.Println(res.Err, "wkwk")
	rows, errQuery := ur.DB.Query(sql, name)
	fmt.Println(rows, "rows di repo")
	var sliceOfUser []entities.User
	for rows.Next() {
		var user entities.User
		rows.Scan(&user.Id, &user.Name)
		sliceOfUser = append(sliceOfUser, user)
	}
	if errQuery != nil {
		return len(sliceOfUser) >= 1, errQuery
	}
	return len(sliceOfUser) >= 1, nil
}
func (ur *UserRepository) InsertUser(name, password string) (entities.User, error) {
	// fmt.Println(name, password, "di repo")
	sql := `
			insert into users(name, password, created_at, updated_at)
			values
			($1, $2, now(), now())
			returning id, name;`

	var user entities.User
	ur.DB.QueryRow(sql, name, password).Scan(&user.Id, &user.Name)

	// fmt.Println(user)
	return user, nil
}
