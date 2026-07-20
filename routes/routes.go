package routes

import (
	"kiddostyle-backend/controllers"
	"kiddostyle-backend/middleware"

	fiber "github.com/gofiber/fiber/v2"
)

// SetupRoutes binds Fiber routes to controller handlers
func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	// 1. Health check endpoint (Public)
	api.Get("/health", controllers.HealthCheck)

	// 2. Authentication Routes
	auth := api.Group("/auth")
	auth.Post("/register", controllers.RegisterAdminSeller)
	auth.Post("/login", controllers.LoginAdminSeller)
	auth.Get("/me", middleware.Protect(), controllers.GetUserSession)
	
	// Frontend Customer Auth
	auth.Post("/customer/register", controllers.RegisterCustomer)
	auth.Post("/customer/login", controllers.LoginCustomer)

	// 3. Protected Content Routes (Admins, Staff, and Sellers)
	protected := api.Group("/", middleware.Protect())

	// S3 Media Uploads
	protected.Post("/upload", controllers.UploadImage)
	protected.Post("/upload/update", controllers.UpdateImage)
	protected.Delete("/upload", controllers.DeleteImage)

	// User Profile Update
	protected.Put("/auth/profile", controllers.UpdateUserProfile)

	// Products CRUD (Admin, Manager, and Seller write permissions)
	protected.Get("/products", controllers.GetProducts)
	protected.Get("/products/:id", controllers.GetProduct)
	protected.Post("/products", middleware.RestrictTo("admin", "seller", "manager"), controllers.CreateProduct)
	protected.Put("/products/:id", middleware.RestrictTo("admin", "seller", "manager"), controllers.UpdateProduct)
	protected.Delete("/products/:id", middleware.RestrictTo("admin"), controllers.DeleteProduct)

	// Categories
	protected.Get("/categories", controllers.GetCategories)
	protected.Post("/categories", middleware.RestrictTo("admin", "manager"), controllers.CreateCategory)
	protected.Put("/categories/:id", middleware.RestrictTo("admin", "manager"), controllers.UpdateCategory)
	protected.Delete("/categories/:id", middleware.RestrictTo("admin"), controllers.DeleteCategory)

	// Brands
	protected.Get("/brands", controllers.GetBrands)
	protected.Post("/brands", middleware.RestrictTo("admin", "manager"), controllers.CreateBrand)
	protected.Put("/brands/:id", middleware.RestrictTo("admin", "manager"), controllers.UpdateBrand)
	protected.Delete("/brands/:id", middleware.RestrictTo("admin"), controllers.DeleteBrand)

	// Orders (Admin views all, Sellers view their portal transactions)
	protected.Get("/orders", controllers.GetOrders)
	protected.Post("/orders", controllers.CreateOrder)
	protected.Put("/orders/:id", middleware.RestrictTo("admin", "seller"), controllers.UpdateOrder)
	protected.Delete("/orders/:id", middleware.RestrictTo("admin"), controllers.DeleteOrder)

	// Customers
	protected.Get("/customers", controllers.GetCustomers)
	protected.Post("/customers", middleware.RestrictTo("admin"), controllers.CreateCustomer)
	protected.Put("/customers/:id", middleware.RestrictTo("admin"), controllers.UpdateCustomer)
	protected.Delete("/customers/:id", middleware.RestrictTo("admin"), controllers.DeleteCustomer)

	// Coupons
	protected.Get("/coupons", controllers.GetCoupons)
	protected.Post("/coupons", middleware.RestrictTo("admin", "manager"), controllers.CreateCoupon)
	protected.Put("/coupons/:id", middleware.RestrictTo("admin", "manager"), controllers.UpdateCoupon)
	protected.Delete("/coupons/:id", middleware.RestrictTo("admin"), controllers.DeleteCoupon)

	// Reviews
	protected.Get("/reviews", controllers.GetReviews)
	protected.Post("/reviews", controllers.CreateReview)
	protected.Put("/reviews/:id", middleware.RestrictTo("admin", "manager"), controllers.UpdateReviewStatus)
	protected.Delete("/reviews/:id", middleware.RestrictTo("admin"), controllers.DeleteReview)

	// Returns
	protected.Get("/returns", controllers.GetReturns)
	protected.Post("/returns", controllers.CreateReturnRequest)
	protected.Put("/returns/:id", middleware.RestrictTo("admin", "manager"), controllers.UpdateReturn)

	// Blog
	protected.Get("/blog", controllers.GetArticles)
	protected.Post("/blog", middleware.RestrictTo("admin", "editor"), controllers.CreateArticle)
	protected.Put("/blog/:id", middleware.RestrictTo("admin", "editor"), controllers.UpdateArticle)
	protected.Delete("/blog/:id", middleware.RestrictTo("admin"), controllers.DeleteArticle)

	// Banners
	protected.Get("/banners", controllers.GetBanners)
	protected.Post("/banners", middleware.RestrictTo("admin", "manager"), controllers.CreateBanner)
	protected.Put("/banners/:id", middleware.RestrictTo("admin", "manager"), controllers.UpdateBanner)
	protected.Delete("/banners/:id", middleware.RestrictTo("admin"), controllers.DeleteBanner)

	// Landing Pages
	protected.Get("/landing-pages", controllers.GetLandingPages)
	protected.Post("/landing-pages", middleware.RestrictTo("admin"), controllers.CreateLandingPage)
	protected.Put("/landing-pages/:id", middleware.RestrictTo("admin"), controllers.UpdateLandingPage)
	protected.Delete("/landing-pages/:id", middleware.RestrictTo("admin"), controllers.DeleteLandingPage)

	// Settings
	protected.Get("/settings", controllers.GetSettings)
	protected.Post("/settings", middleware.RestrictTo("admin"), controllers.UpdateSettings)

	// Roles
	protected.Get("/roles", controllers.GetRoles)
	protected.Post("/roles", middleware.RestrictTo("admin"), controllers.CreateRole)
	protected.Put("/roles/:id", middleware.RestrictTo("admin"), controllers.UpdateRole)
	protected.Delete("/roles/:id", middleware.RestrictTo("admin"), controllers.DeleteRole)

	// Dashboard & Financial Analytics
	protected.Get("/analytics", middleware.RestrictTo("admin", "manager", "seller"), controllers.GetDashboardAnalytics)

	// Customer Trail/Fitting Profile (Protected for Customers)
	customerTrail := api.Group("/customer/trail", middleware.Protect())
	customerTrail.Get("/", controllers.GetCustomerTrailImages)
	customerTrail.Post("/", controllers.UpdateCustomerTrailImage)
	customerTrail.Delete("/:slot", controllers.DeleteCustomerTrailImage)


		// Products CRUD (Admin, Manager, and Seller write permissions)
	protected.Get("/products", controllers.GetProducts)
	protected.Get("/products/:id", controllers.GetProduct)
	protected.Post("/products", middleware.RestrictTo("admin", "seller", "manager"), controllers.CreateProduct)
	protected.Put("/products/:id", middleware.RestrictTo("admin", "seller", "manager"), controllers.UpdateProduct)
	protected.Delete("/products/:id", middleware.RestrictTo("admin"), controllers.DeleteProduct)
}