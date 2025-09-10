package main

import (
	"fmt"
	"library-api/internal/handler"
	"library-api/internal/middlerware"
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

	errInitLogger := pkg.InitZapLogger()
	if errInitLogger != nil {
		fmt.Println(" ====== INISIALISASI LOGGER GAGAL")
		// log.Flags()
	}
	defer pkg.Logger.Sync()
	//
	repo := repositroy.NewBookRepository(db)
	txManager := repositroy.NewTxManagerInterface(db)
	// txManager := NewManager(db)
	// usecase := &usecases.Usecase{Repository: repo}
	usecase := usecases.NewBookUsecase(repo, txManager)
	// handler := &handler.BookHandler{Usecase: usecase}
	handle := handler.NewBookHandler(usecase)

	userRepo := repositroy.NewUserRepository(db)
	userUsecase := usecases.NewUserUsecase(userRepo)
	userHandler := handler.NewUserHandler(userUsecase)

	router := gin.Default()
	router.Use(middlerware.LoggerMiddleware)
	router.Use(middlerware.ErrorMiddleware())
	// router.Use(middlerware.TimeoutMiddleware)
	// router.Use(middlerware.AuthMiddleware())
	routes.BookRouter(router, handle)
	routes.UserRouter(router, userHandler)

	// x := gin.New()
	// x.Use()
	// ginServer := http.Server{}
	// ginServer.listenAndServe()
	errRun := router.Run()
	fmt.Println("server is running")
	if errRun != nil {
		fmt.Print("error running server")
		log.Fatal(errRun)
		return
	}
}
