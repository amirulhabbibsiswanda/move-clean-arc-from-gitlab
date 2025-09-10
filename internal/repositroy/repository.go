package repositroy

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"library-api/entities"
	"library-api/interfaces"
	"library-api/internal/apperror"
)

type Repository struct {
	// DB interfaces.DBInterface
	DB *sql.DB
}

// func NewBookRepository(db interfaces.DBInterface) *Repository {
func NewBookRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) GetExecutor(ctx context.Context) interfaces.DBInterface {
	contextValue := ctx.Value(TxKey{})
	if contextValue != nil {
		return contextValue.(*sql.Tx)
	}
	return r.DB
}
func (r *Repository) FetchAllBooks(ctx context.Context) ([]entities.Book, error) {

	sql := `
		select b.id,b.title,b.description,b.quantity,b.cover,b.created_at,b.updated_at,b.deleted_at,a.id,a.name,a.created_at,a.updated_at
			from books b
			join authors a 
			on b.author_id = a.id;`

	rows, err := r.DB.QueryContext(ctx, sql)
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

func (r *Repository) SelectAllBooksByTitle(ctx context.Context, queryTitle string) ([]entities.Book, error) {
	fmt.Println("masuk ke repo search")
	sql := `
		select b.id,b.title,b.description,b.quantity,b.cover,b.created_at,b.updated_at,b.deleted_at,a.id,a.name,a.created_at,a.updated_at
			from books b
			join authors a 
			on b.author_id = a.id
			where b.title = $1;`
	// r.DB.QueryContext(nil,sql,)
	// searchQuery := "%" + queryTitle + "%"
	rows, errQuery := r.DB.QueryContext(ctx, sql, queryTitle)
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

func (r *Repository) InsertBook(ctx context.Context, title, description, cover string, quantity, authorId int) (entities.Book, error) {

	sql := `
        insert into books(title, description, quantity, cover, created_at, updated_at, author_id)
        values 
        ($1, $2, $3, $4, now(), now(), $5)
        RETURNING id, title, description, quantity, cover, created_at, updated_at, author_id;`

	var createdBook entities.Book
	err := r.DB.QueryRowContext(ctx,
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

func (r *Repository) TransactionInsertBorrowBook(ctx context.Context, userId, bookId int, bookName string) error {
	// connection := ctx.Value(TxKey{})
	// fmt.Println(connection, " <connection> ", ctx.Value(TxKey{}))
	connection := r.GetExecutor(ctx)

	var quantity int
	sqlSelectForUpdate := `
						select quantity
						from books
						where id = $1
						for update;`

	err := connection.QueryRowContext(ctx, sqlSelectForUpdate, bookId).Scan(&quantity)
	if err != nil {
		if err == sql.ErrNoRows {
			return apperror.ErrBookNotFound
		}
		return err
	}

	if quantity < 1 {
		return apperror.ErrBookOutOfStock
	}
	sqlQuantity := `
					update books
					set quantity = quantity -1, updated_at = now()
					where id = $1;`

	resultQueryQuantity, errSqlQuantity := connection.ExecContext(ctx, sqlQuantity, bookId)
	if errSqlQuantity != nil {
		fmt.Println(&errSqlQuantity, "ini error di sql quantity")
		return errSqlQuantity
	}
	numberOfRow, errResultAffected := resultQueryQuantity.RowsAffected()
	if numberOfRow != 1 {
		fmt.Println("result yang affected tidak satu >>>>")
		return errResultAffected
	}

	sql := `
			insert into borrow_books (user_id, book_id, created_at, updated_at)
			values
			($1,$2, now(), now());`

	resultInsertBorrowBook, errInsertBorrowBook := connection.ExecContext(ctx, sql, userId, bookId)
	if errInsertBorrowBook != nil {
		fmt.Println(errInsertBorrowBook)
		return errInsertBorrowBook
	}
	rowAffected, errRowAffected := resultInsertBorrowBook.RowsAffected()
	if errRowAffected != nil {
		return errRowAffected
	}

	if rowAffected != 1 {
		fmt.Println("yang diinsert ke borrow book tidak satu >>> ")
		return errors.New("yang diinsert ke borrow book tidak satu >>> ")
	}

	return nil
}

func (r *Repository) TransactionReturnBook(ctx context.Context, userId, bookId int, bookName string) error {
	connection := r.GetExecutor(ctx)
	var borrowBookId int
	sqlFindUserIdAndBookId := `
							select id
							from borrow_books
							where user_id = $1 and book_id = $2 and deleted_at is null;`
	errFindBorrowBookId := connection.QueryRowContext(ctx, sqlFindUserIdAndBookId, userId, bookId).Scan(&borrowBookId)
	if errFindBorrowBookId != nil {
		// fmt.Println("user id dan book id", userId, "dan ", bookId)
		// fmt.Println(errFindBorrowBookId, "==========")
		return apperror.ErrUserDidntBorrowTheBook
	}

	var quantity int
	sqlSelectForUpdate := `
						select quantity
						from books
						where id = $1
						for update;`

	err := connection.QueryRowContext(ctx, sqlSelectForUpdate, bookId).Scan(&quantity)
	if err != nil {
		if err == sql.ErrNoRows {
			return apperror.ErrBookNotFound
		}
		return err
	}

	sqlUpdateDeletedAt := `
							update borrow_books
							set updated_at = now(), deleted_at = now()
							where id = $1;`
	// fmt.Println(findBorrowBookId, "----")
	resultUpdateDeletedAt, errUpdatedDeletedAt := connection.ExecContext(ctx, sqlUpdateDeletedAt, borrowBookId)
	if errUpdatedDeletedAt != nil {
		return errUpdatedDeletedAt
	}
	numberOfRowAffected, errRowAffected := resultUpdateDeletedAt.RowsAffected()
	if errRowAffected != nil {
		return errRowAffected
	}
	fmt.Println(numberOfRowAffected, "number of row affected pas update tabel borrow")
	if numberOfRowAffected != 1 {
		// fmt.Println("row yang diupdate tidak sama dengan satu >>> ")
		return errors.New("row yang diupdate tidak sama dengan satu >>> ")
	}

	sqlUpdateBookQuantity := `
							update books
							set quantity = quantity + 1, updated_at = now()
							where id = $1;`
	resultUpdateBookQuantity, errUpdateBookQuantity := connection.ExecContext(ctx, sqlUpdateBookQuantity, bookId)
	if errUpdateBookQuantity != nil {
		return errUpdateBookQuantity
	}
	numberOfUpdateBookQuantity, errRowAffecttedBookQuantity := resultUpdateBookQuantity.RowsAffected()
	if errRowAffecttedBookQuantity != nil {
		return errRowAffecttedBookQuantity
	}
	// fmt.Println(numberOfUpdateBookQuantity, " wkwk")
	if numberOfUpdateBookQuantity != 1 {
		// fmt.Println("row yang diupdate tidak sama dengan satu >>> ")
		return errors.New("row yang diupdate tidak sama dengan satu <<<< ")
	}

	return nil
}

// func (r *Repository) DeleteBorrowBook(ctx context.Context, userId, bookId int, bookName string) (entities.UserBorrowBook, error) {

// 	sqlQueryRow := `
// 					select id
// 					from borrow_books
// 					where user_id = $1 and book_id = $2 and deleted_at is null;`

// 	var findBorrowBookId int
// 	err := r.DB.QueryRowContext(ctx, sqlQueryRow, userId, bookId).Scan(&findBorrowBookId)
// 	if err != nil {
// 		return entities.UserBorrowBook{}, err
// 	}
// 	// fmt.Println(findBorrowBookId)

// 	sqlUpdateDeletedAt := `
// 							update borrow_books
// 							set updated_at = now(), deleted_at = now()
// 							where user_id =$1 and id = $2;`
// 	// fmt.Println(findBorrowBookId, "----")
// 	_, errUpdateBorrowBook := r.DB.ExecContext(ctx, sqlUpdateDeletedAt, userId, findBorrowBookId)
// 	if errUpdateBorrowBook != nil {
// 		fmt.Println(errUpdateBorrowBook, "<><><><>")
// 		return entities.UserBorrowBook{}, errUpdateBorrowBook
// 	}

// 	sqlUpdateBokkQuantity := `
// 							update books
// 							set quantity = quantity + 1, updated_at = now()
// 							where id = $1;`
// 	_, errUpdateQuantity := r.DB.ExecContext(ctx, sqlUpdateBokkQuantity, bookId)
// 	if errUpdateQuantity != nil {
// 		fmt.Println(errUpdateQuantity, "<><><><>")
// 		return entities.UserBorrowBook{}, errUpdateQuantity
// 	}

// 	return entities.UserBorrowBook{BookName: bookName}, nil
// }
