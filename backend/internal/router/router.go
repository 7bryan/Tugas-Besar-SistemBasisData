package router

import (
	"database/sql"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/config"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/handler"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/middleware"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/repository"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/service"
	"github.com/gin-gonic/gin"
)

func SetupRouter(db *sql.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORSMiddleware())

	// Repositories
	authRepo := repository.NewAuthRepository(db)
	karyawanRepo := repository.NewKaryawanRepository(db)
	kendaraanRepo := repository.NewKendaraanRepository(db)
	pelangganRepo := repository.NewPelangganRepository(db)
	rentalRepo := repository.NewRentalRepository(db)
	pembayaranRepo := repository.NewPembayaranRepository(db)

	// Services
	authService := service.NewAuthService(authRepo, cfg.JWTSecret)
	karyawanService := service.NewKaryawanService(karyawanRepo)
	kendaraanService := service.NewKendaraanService(kendaraanRepo)
	pelangganService := service.NewPelangganService(pelangganRepo)
	rentalService := service.NewRentalService(rentalRepo, kendaraanRepo)
	pembayaranService := service.NewPembayaranService(pembayaranRepo, rentalRepo)

	// Handlers
	authHandler := handler.NewAuthHandler(authService)
	karyawanHandler := handler.NewKaryawanHandler(karyawanService)
	kendaraanHandler := handler.NewKendaraanHandler(kendaraanService)
	pelangganHandler := handler.NewPelangganHandler(pelangganService)
	rentalHandler := handler.NewRentalHandler(rentalService)
	pembayaranHandler := handler.NewPembayaranHandler(pembayaranService)

	// Public Auth Routes
	auth := r.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/logout", authHandler.Logout)
	}

	// Protected Routes (Requires valid Bearer JWT)
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		// Pelanggan
		pelanggan := protected.Group("/pelanggan")
		{
			pelanggan.GET("", pelangganHandler.GetAll)
			pelanggan.GET("/:id", pelangganHandler.GetByID)
			pelanggan.POST("", pelangganHandler.Create)
			pelanggan.PUT("/:id", pelangganHandler.Update)
			pelanggan.DELETE("/:id", pelangganHandler.Delete)
			pelanggan.GET("/:id/rental", pelangganHandler.GetRentals)
		}

		// Kendaraan (Note: /tersedia MUST be registered before /:id)
		kendaraan := protected.Group("/kendaraan")
		{
			kendaraan.GET("", kendaraanHandler.GetAll)
			kendaraan.GET("/tersedia", kendaraanHandler.GetTersedia)
			kendaraan.GET("/:id", kendaraanHandler.GetByID)
			kendaraan.POST("", kendaraanHandler.Create)
			kendaraan.PUT("/:id", kendaraanHandler.Update)
			kendaraan.DELETE("/:id", kendaraanHandler.Delete)
		}

		// Karyawan
		karyawan := protected.Group("/karyawan")
		{
			karyawan.GET("", karyawanHandler.GetAll)
			karyawan.GET("/:id", karyawanHandler.GetByID)
			karyawan.POST("", karyawanHandler.Create)
			karyawan.PUT("/:id", karyawanHandler.Update)
			karyawan.DELETE("/:id", karyawanHandler.Delete)
		}

		// Rental
		rental := protected.Group("/rental")
		{
			rental.GET("", rentalHandler.GetAll)
			rental.GET("/:id", rentalHandler.GetByID)
			rental.POST("", rentalHandler.Create)
			rental.PUT("/:id", rentalHandler.Update)
			rental.PATCH("/:id/status", rentalHandler.UpdateStatus)
			rental.DELETE("/:id", rentalHandler.Delete)
			rental.GET("/:id/pembayaran", pembayaranHandler.GetByRentalID)
		}

		// Pembayaran
		pembayaran := protected.Group("/pembayaran")
		{
			pembayaran.GET("", pembayaranHandler.GetAll)
			pembayaran.POST("", pembayaranHandler.Create)
			pembayaran.PUT("/:id", pembayaranHandler.Update)
			pembayaran.DELETE("/:id", pembayaranHandler.Delete)
		}
	}

	return r
}
