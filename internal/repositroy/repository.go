package repositroy

import (
	"database/sql"
	"fmt"
	"library-api/entities"
)

type Repository struct {
	DB *sql.DB
}

func NewBookRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}
func (r *Repository) FetchAllBooks() ([]entities.Book, error) {
	sql := `
		select b.id,b.title,b.description,b.quantity,b.cover,b.created_at,b.updated_at,b.deleted_at,a.id,a.name,a.created_at,a.updated_at
			from books b
			join authors a 
			on b.author_id = a.id;`

	rows, err := r.DB.Query(sql)
	if err != nil {
		fmt.Println("eror di query")
		return nil, err
	}

	var sliceOfBooks []entities.Book
	for rows.Next() {
		var book entities.Book

		err := rows.Scan(&book.Id, &book.Title, &book.Description, &book.Quantity, &book.Cover, &book.Created_At, &book.Updated_At, &book.Deleted_At, &book.Author.Id, &book.Author.Name, &book.Author.CreatedAt, &book.Author.UpdatedAt)
		if err != nil {

			return nil, err
		}

		sliceOfBooks = append(sliceOfBooks, book)
	}
	return sliceOfBooks, nil
}

func (r *Repository) SelectAllBooksByTitle(queryTitle string) ([]entities.Book, error) {
	fmt.Println("masuk ke repo search")
	sql := `
		select b.id,b.title,b.description,b.quantity,b.cover,b.created_at,b.updated_at,b.deleted_at,a.id,a.name,a.created_at,a.updated_at
			from books b
			join authors a 
			on b.author_id = a.id
			where b.title = $1;`

	// searchQuery := "%" + queryTitle + "%"
	rows, errQuery := r.DB.Query(sql, queryTitle)
	if errQuery != nil {
		fmt.Println(errQuery, "error di query")
		return nil, errQuery
	}

	var sliceOfBooksBySearch []entities.Book
	for rows.Next() {
		var perBook entities.Book
		err := rows.Scan(&perBook.Id, &perBook.Title, &perBook.Description, &perBook.Quantity, &perBook.Cover, &perBook.Created_At, &perBook.Updated_At, &perBook.Deleted_At, &perBook.Author.Id, &perBook.Author.Name, &perBook.Author.CreatedAt, &perBook.Author.UpdatedAt)
		if err != nil {
			fmt.Println(err, "error scan")
			return nil, err
		}

		sliceOfBooksBySearch = append(sliceOfBooksBySearch, perBook)
	}
	return sliceOfBooksBySearch, nil
}

func (r *Repository) InsertBook(title, description, cover string, quantity, authorId int) (entities.Book, error) {

	sql := `
        insert into books(title, description, quantity, cover, created_at, updated_at, author_id)
        values 
        ($1, $2, $3, $4, now(), now(), $5)
        RETURNING id, title, description, quantity, cover, created_at, updated_at, author_id;`

	var createdBook entities.Book
	err := r.DB.QueryRow(
		sql,
		title,
		description,
		quantity,
		cover,
		authorId,
	).Scan(
		&createdBook.Id,
		&createdBook.Title,
		&createdBook.Description,
		&createdBook.Quantity,
		&createdBook.Cover,
		&createdBook.Created_At,
		&createdBook.Updated_At,
		&createdBook.Author.Id,
	)
	if err != nil {
		fmt.Println(err, "error di insert book repo")
		return entities.Book{}, err
	}
	return createdBook, nil
}

func (r *Repository) InsertBorrowBook(userId, bookId int, bookName string) (entities.UserBorrowBook, error) {

	sql := `
			insert into borrow_books (user_id, book_id, created_at, updated_at)
			values
			($1,$2, now(), now());`

	result, err := r.DB.Exec(sql, userId, bookId)
	if err != nil {
		fmt.Println(err)
		return entities.UserBorrowBook{}, err
	}
	fmt.Println(&result, "ini result exec di repository")

	sqlQuantity := `
					update books
					set quantity = quantity -1, updated_at = now()
					where id = $1;`

	resultQueryQuantity, errSqlQuantity := r.DB.Exec(sqlQuantity, bookId)
	if errSqlQuantity != nil {
		fmt.Println(&errSqlQuantity, "ini error di sql quantity")
		return entities.UserBorrowBook{}, errSqlQuantity
	}
	fmt.Println(resultQueryQuantity, "ini result query quantity")

	return entities.UserBorrowBook{BookName: bookName}, nil
}

func (r *Repository) DeleteBorrowBook(userId, bookId int, bookName string) (entities.UserBorrowBook, error) {

	sqlQueryRow := `
					select id
					from borrow_books
					where user_id = $1 and book_id = $2 and deleted_at is null;`

	var findBorrowBookId int
	err := r.DB.QueryRow(sqlQueryRow, userId, bookId).Scan(&findBorrowBookId)
	if err != nil {
		return entities.UserBorrowBook{}, err
	}
	// fmt.Println(findBorrowBookId)

	sqlUpdateDeletedAt := `
							update borrow_books
							set updated_at = now(), deleted_at = now()
							where user_id =$1 and id = $2;`
	// fmt.Println(findBorrowBookId, "----")
	_, errUpdateBorrowBook := r.DB.Exec(sqlUpdateDeletedAt, userId, findBorrowBookId)
	if errUpdateBorrowBook != nil {
		fmt.Println(errUpdateBorrowBook, "<><><><>")
		return entities.UserBorrowBook{}, errUpdateBorrowBook
	}

	sqlUpdateBokkQuantity := `
							update books
							set quantity = quantity + 1, updated_at = now()
							where id = $1;`
	_, errUpdateQuantity := r.DB.Exec(sqlUpdateBokkQuantity, bookId)
	if errUpdateQuantity != nil {
		fmt.Println(errUpdateQuantity, "<><><><>")
		return entities.UserBorrowBook{}, errUpdateQuantity
	}

	return entities.UserBorrowBook{BookName: bookName}, nil
}
