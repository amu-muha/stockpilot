package router

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/amu-muha/stockpilot/internal/analytics"
	"github.com/amu-muha/stockpilot/internal/auth"
	"github.com/amu-muha/stockpilot/internal/cache"
	"github.com/amu-muha/stockpilot/internal/category"
	"github.com/amu-muha/stockpilot/internal/config"
	"github.com/amu-muha/stockpilot/internal/health"
	"github.com/amu-muha/stockpilot/internal/inventory"
	"github.com/amu-muha/stockpilot/internal/middleware"
	"github.com/amu-muha/stockpilot/internal/notification"
	"github.com/amu-muha/stockpilot/internal/product"
	"github.com/amu-muha/stockpilot/internal/sale"
	"github.com/amu-muha/stockpilot/internal/supplier"
	"github.com/amu-muha/stockpilot/internal/user"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Dependencies holds the infrastructure required to construct the HTTP router.
type Dependencies struct {
	Config *config.Config
	Pool   *pgxpool.Pool
	Cache  *cache.Client
	Logger *slog.Logger
}

// New constructs the Chi router with all middleware and /api/v1 routes.
func New(deps Dependencies) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CORS(deps.Config.CORSAllowedOrigins))
	r.Use(middleware.Logging(deps.Logger))

	authRepo := auth.NewRepository(deps.Pool)
	authSvc := auth.NewService(authRepo, deps.Config)
	authHandler := auth.NewHandler(authSvc, deps.Config.AppEnv == "production", deps.Config.RefreshTokenTTL)

	userRepo := user.NewRepository(deps.Pool)
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	catRepo := category.NewRepository(deps.Pool)
	catSvc := category.NewService(catRepo, deps.Cache)
	catHandler := category.NewHandler(catSvc)

	supRepo := supplier.NewRepository(deps.Pool)
	supSvc := supplier.NewService(supRepo)
	supHandler := supplier.NewHandler(supSvc)

	prodRepo := product.NewRepository(deps.Pool)
	prodSvc := product.NewService(prodRepo, deps.Cache)
	prodHandler := product.NewHandler(prodSvc)

	invRepo := inventory.NewRepository(deps.Pool)
	invSvc := inventory.NewService(invRepo, prodSvc)
	invHandler := inventory.NewHandler(invSvc)

	saleRepo := sale.NewRepository(deps.Pool)
	saleSvc := sale.NewService(saleRepo, prodSvc)
	saleHandler := sale.NewHandler(saleSvc)

	analyticsRepo := analytics.NewRepository(deps.Pool)
	analyticsSvc := analytics.NewService(analyticsRepo, deps.Cache)
	analyticsHandler := analytics.NewHandler(analyticsSvc)

	notifRepo := notification.NewRepository(deps.Pool)
	notifSvc := notification.NewService(notifRepo)
	notifHandler := notification.NewHandler(notifSvc)

	healthHandler := health.NewHandler(deps.Pool, deps.Cache)

	requireAuth := middleware.RequireAuth(deps.Config.JWTAccessSecret)

	r.Route("/api/v1", func(api chi.Router) {
		// Public health endpoints
		api.Get("/health", healthHandler.Basic)
		api.Get("/health/live", healthHandler.Live)
		api.Get("/health/ready", healthHandler.Ready)

		// Public auth endpoints with strict IP rate limiting
		api.Route("/auth", func(ar chi.Router) {
			ar.With(middleware.RateLimit(deps.Cache, "auth_register", 5, time.Hour, false)).Post("/register", authHandler.Register)
			ar.With(middleware.RateLimit(deps.Cache, "auth_login", 5, time.Minute, false)).Post("/login", authHandler.Login)
			ar.Post("/refresh", authHandler.Refresh)

			ar.Group(func(priv chi.Router) {
				priv.Use(requireAuth)
				priv.Post("/logout", authHandler.Logout)
				priv.Get("/me", authHandler.Me)
				priv.Patch("/me", authHandler.UpdateMe)
				priv.Post("/change-password", authHandler.ChangePassword)
			})
		})

		// Protected API routes
		api.Group(func(priv chi.Router) {
			priv.Use(requireAuth)
			priv.Use(middleware.RateLimit(deps.Cache, "api_general", 60, time.Minute, true))

			// Admin-only deep health
			priv.With(middleware.RequireRoles("ADMIN")).Get("/health/deep", healthHandler.Deep)

			// User management (ADMIN)
			priv.Route("/users", func(ur chi.Router) {
				ur.Use(middleware.RequireRoles("ADMIN"))
				ur.Get("/", userHandler.List)
				ur.Post("/", userHandler.Create)
				ur.Get("/{id}", userHandler.Get)
				ur.Patch("/{id}", userHandler.Update)
				ur.Patch("/{id}/role", userHandler.UpdateRole)
				ur.Patch("/{id}/status", userHandler.UpdateStatus)
				ur.Delete("/{id}", userHandler.Delete)
			})

			// Products
			priv.Route("/products", func(pr chi.Router) {
				pr.With(middleware.RateLimit(deps.Cache, "product_reads", 100, time.Minute, true)).Get("/", prodHandler.List)
				pr.With(middleware.RequireRoles("ADMIN", "MANAGER")).Get("/low-stock", prodHandler.LowStock)
				pr.With(middleware.RateLimit(deps.Cache, "product_reads", 100, time.Minute, true)).Get("/{id}", prodHandler.Get)
				pr.With(middleware.RequireRoles("ADMIN", "MANAGER")).Post("/", prodHandler.Create)
				pr.With(middleware.RequireRoles("ADMIN", "MANAGER")).Put("/{id}", prodHandler.Update)
				pr.With(middleware.RequireRoles("ADMIN")).Delete("/{id}", prodHandler.Delete)
				pr.With(middleware.RequireRoles("ADMIN", "MANAGER")).Get("/{id}/movements", prodHandler.Movements)
				pr.With(middleware.RequireRoles("ADMIN", "MANAGER")).Get("/{id}/sales", prodHandler.SalesHistory)
			})

			// Categories
			priv.Route("/categories", func(cr chi.Router) {
				cr.Get("/", catHandler.List)
				cr.Get("/{id}", catHandler.Get)
				cr.With(middleware.RequireRoles("ADMIN", "MANAGER")).Post("/", catHandler.Create)
				cr.With(middleware.RequireRoles("ADMIN", "MANAGER")).Put("/{id}", catHandler.Update)
				cr.With(middleware.RequireRoles("ADMIN")).Delete("/{id}", catHandler.Delete)
			})

			// Suppliers
			priv.Route("/suppliers", func(sr chi.Router) {
				sr.Use(middleware.RequireRoles("ADMIN", "MANAGER"))
				sr.Get("/", supHandler.List)
				sr.Get("/{id}", supHandler.Get)
				sr.Post("/", supHandler.Create)
				sr.Put("/{id}", supHandler.Update)
				sr.With(middleware.RequireRoles("ADMIN")).Delete("/{id}", supHandler.Delete)
			})

			// Inventory
			priv.Route("/inventory", func(ir chi.Router) {
				ir.Use(middleware.RequireRoles("ADMIN", "MANAGER"))
				ir.Post("/stock-in", invHandler.StockIn)
				ir.Post("/stock-out", invHandler.StockOut)
				ir.Post("/adjustments", invHandler.Adjust)
				ir.Post("/returns", invHandler.Return)
				ir.Get("/movements", invHandler.ListMovements)
				ir.Get("/summary", invHandler.Summary)
			})

			// Sales
			priv.Route("/sales", func(sr chi.Router) {
				sr.With(middleware.RequireRoles("ADMIN", "MANAGER", "STAFF")).Post("/", saleHandler.Create)
				sr.With(middleware.RequireRoles("ADMIN", "MANAGER")).Get("/", saleHandler.List)
				sr.With(middleware.RequireRoles("ADMIN", "MANAGER", "STAFF")).Get("/{id}", saleHandler.Get)
				sr.With(middleware.RequireRoles("ADMIN", "MANAGER", "STAFF")).Get("/{id}/items", saleHandler.GetItems)
				sr.With(middleware.RequireRoles("ADMIN", "MANAGER")).Post("/{id}/cancel", saleHandler.Cancel)
			})

			// Analytics
			priv.Route("/analytics", func(ar chi.Router) {
				ar.Use(middleware.RequireRoles("ADMIN", "MANAGER"))
				ar.Get("/overview", analyticsHandler.Overview)
				ar.Get("/sales", analyticsHandler.Sales)
				ar.Get("/inventory", analyticsHandler.Inventory)
				ar.Get("/top-products", analyticsHandler.TopProducts)
				ar.Get("/stock-alerts", analyticsHandler.StockAlerts)
			})

			// Notifications
			priv.Route("/notifications", func(nr chi.Router) {
				nr.Get("/", notifHandler.List)
				nr.Get("/unread-count", notifHandler.UnreadCount)
				nr.Patch("/read-all", notifHandler.MarkAllRead)
				nr.Patch("/{id}/read", notifHandler.MarkRead)
				nr.Delete("/{id}", notifHandler.Delete)
			})
		})
	})

	return r
}

