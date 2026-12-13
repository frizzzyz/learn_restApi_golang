package routes

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"pos-api/internal/handler"
	"pos-api/internal/middleware"
	"pos-api/internal/model"
	"pos-api/internal/repository"
	"pos-api/internal/response"
	"pos-api/internal/security"
	"pos-api/internal/service"
)

// Register mendaftarkan semua route. Handler baru ditambahkan di sini,
// bukan di main.go.
func Register(r *gin.Engine, db *gorm.DB, tokens *security.TokenManager) {
	health := handler.NewHealth(db)
	r.GET("/health", health.Check)
	r.HandleMethodNotAllowed = true
	r.NoRoute(func(c *gin.Context) {
		response.Fail(c, http.StatusNotFound, "endpoint tidak ditemukan")
	})
	r.NoMethod(func(c *gin.Context) {
		response.Fail(c, http.StatusMethodNotAllowed, "metode tidak didukung endpoint ini")
	})

	categoryRepo := repository.NewCategoryRepository(db)
	productRepo := repository.NewProductRepository(db)
	userRepo := repository.NewUserRepository(db)
	saleRepo := repository.NewSaleRepository(db)
	tableRepo := repository.NewTableRepository(db)

	authService := service.NewAuthService(userRepo, tokens)
	categoryService := service.NewCategoryService(categoryRepo)
	productService := service.NewProductService(productRepo, categoryRepo)
	userService := service.NewUserService(userRepo)
	saleService := service.NewSaleService(saleRepo, productRepo)
	tableService := service.NewTableService(tableRepo)

	authHandler := handler.NewAuth(authService)
	categoryHandler := handler.NewCategory(categoryService)
	productHandler := handler.NewProduct(productService)
	userHandler := handler.NewUser(userService)
	saleHandler := handler.NewSale(saleService)
	tableHandler := handler.NewTable(tableService)

	apiLimit := middleware.NewRateLimiter(240, time.Minute)
	loginLimit := middleware.NewRateLimiter(10, time.Minute)

	api := r.Group("/api/v1")
	api.Use(
		middleware.BodyLimit(1<<20),
		middleware.RateLimit(apiLimit, "terlalu banyak permintaan, coba lagi nanti"),
	)
	{
		api.POST(
			"/auth/login",
			middleware.RateLimit(loginLimit, "terlalu banyak percobaan login, coba lagi nanti"),
			authHandler.Login,
		)
	}

	authenticated := api.Group("")
	authenticated.Use(middleware.Auth(tokens, userRepo))
	{
		authenticated.GET("/categories", categoryHandler.List)
		authenticated.GET("/categories/:id", categoryHandler.Get)
		authenticated.GET("/products", productHandler.List)
		authenticated.GET("/products/:id", productHandler.Get)
		authenticated.GET("/tables", tableHandler.List)

		// Riwayat transaksi tidak punya endpoint hapus. Transaksi yang sudah
		// dibayar disimpan permanen.
		authenticated.POST("/sales", saleHandler.Checkout)
		authenticated.GET("/sales", saleHandler.List)
		authenticated.GET("/sales/:id", saleHandler.Get)
		authenticated.GET("/reports/summary", saleHandler.Summary)
	}

	// Katalog dan status meja hanya diubah owner/admin. Cashier tetap bisa
	// membaca katalog dan daftar meja untuk kebutuhan transaksi.
	adminOnly := authenticated.Group("")
	adminOnly.Use(middleware.RequireRole(model.RoleOwner, model.RoleAdmin))
	{
		adminOnly.POST("/categories", categoryHandler.Create)
		adminOnly.PUT("/categories/:id", categoryHandler.Update)
		adminOnly.DELETE("/categories/:id", categoryHandler.Delete)
		adminOnly.POST("/products", productHandler.Create)
		adminOnly.PUT("/products/:id", productHandler.Update)
		adminOnly.DELETE("/products/:id", productHandler.Delete)
		adminOnly.PATCH("/tables/:id/status", tableHandler.SetStatus)
	}

	ownerOnly := authenticated.Group("/users")
	ownerOnly.Use(middleware.RequireRole(model.RoleOwner))
	{
		ownerOnly.GET("", userHandler.List)
		ownerOnly.POST("", userHandler.Create)
		ownerOnly.PATCH("/:id/status", userHandler.SetStatus)
	}
}
