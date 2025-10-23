package main

import (
	"context"
	"fmt"
	"library-api/internal/handler"
	"library-api/internal/middlerware"
	"library-api/internal/repositroy"
	"library-api/internal/routes"
	"library-api/pkg"
	"library-api/usecases"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
)

func main() {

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
	ctx := context.Background()
	metricsShutdown, err := pkg.InitMetrics(ctx, "backend", "http://otel-collector:4318")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize metrics: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := metricsShutdown(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "failed to shutdown metrics: %v\n", err)
		}
	}()

	repo := repositroy.NewBookRepository(db)
	txManager := repositroy.NewTxManagerInterface(db)
	usecase := usecases.NewBookUsecase(repo, txManager)
	handle := handler.NewBookHandler(usecase)

	userRepo := repositroy.NewUserRepository(db)
	userUsecase := usecases.NewUserUsecase(userRepo)
	userHandler := handler.NewUserHandler(userUsecase)

	router := gin.Default()
	router.Use(cors.Default())
	// ======================
	// config := cors.DefaultConfig()

	// // 1. Tentukan origin frontend Anda (tanpa trailing slash lebih aman)
	// config.AllowOrigins = []string{"http://localhost:5173"}

	// // 2. Izinkan semua method yang akan Anda pakai,
	// //    TERMASUK 'OPTIONS' untuk preflight request
	// config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}

	// // 3. Izinkan header yang dikirim frontend. 'Authorization' pasti akan
	// //    Anda butuhkan nanti untuk token JWT.
	// config.AllowHeaders = []string{"Origin", "Content-type", "Authorization"}

	// // 4. Izinkan credentials (penting jika Anda berencana menggunakan cookies/session)
	// config.AllowCredentials = true

	// // 5. Atur MaxAge
	// config.MaxAge = 12 * time.Hour

	// // Hapus `AllowOriginFunc` seluruhnya!

	// router.Use(cors.New(config))
	// // --- AKHIR KONFIGURASI CORS ---
	// //=====================

	router.Use(middlerware.LoggerMiddleware)
	router.Use(middlerware.ErrorMiddleware())
	router.Use(middlerware.MetricsMiddleware())
	pprof.Register(router)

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
