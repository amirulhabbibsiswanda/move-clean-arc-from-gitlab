package main

import (
	"fmt"
	"library-api/internal/handler"
	"library-api/internal/repositroy"
	"library-api/internal/routes"
	"library-api/pkg"
	"library-api/usecases"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// fmt.Println("sk")

	db, err := pkg.ConnectDB()
	if err != nil {
		fmt.Println("error connect databse")
		log.Fatal(err)
		return
	}
	//
	repo := repositroy.NewBookRepository(db)
	// usecase := &usecases.Usecase{Repository: repo}
	usecase := usecases.NewBookUsecase(repo)
	// handler := &handler.BookHandler{Usecase: usecase}
	handler := handler.NewBookHandler(usecase)

	route := gin.Default()
	routes.BookRouter(route, handler)

	// ginServer := http.Server{}
	// ginServer.listenAndServe()
	errRun := route.Run()
	fmt.Println("server is running")
	if errRun != nil {
		fmt.Print("error running server")
		log.Fatal(errRun)
		return
	}
}
