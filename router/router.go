package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/project-app-inventory-restapi-golang/handler"
	mCustom "github.com/project-app-inventory-restapi-golang/middleware"
	"github.com/project-app-inventory-restapi-golang/service"
	"go.uber.org/zap"
)

func NewRouter(handler handler.Handler, service service.Service, log *zap.Logger) *chi.Mux {
	r := chi.NewRouter()
	mw := mCustom.NewMiddlewareCustom(service, log)
	r.Mount("/api/v1", ApiV1(handler, mw))
	return r
}

func ApiV1(handler handler.Handler, mw mCustom.MiddlewareCustom) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(mw.Logging)

	r.Route("/", func(r chi.Router) {
		r.Route("/", func(r chi.Router) {
			r.Use(mw.AuthMiddleware())
			r.Use(mw.RequirePermission("super admin", "admin", "staff"))
			// Low stock items
			r.Get("/low-stock", handler.ItemHandler.GetLowStock)

			// Profile
			r.Get("/profile", handler.UserHandler.GetProfile)
			r.Put("/profile", handler.UserHandler.UpdateProfile)

			// Stock management
			r.Get("/records", handler.StockHandler.GetAll)
			r.Get("/records/{id}", handler.StockHandler.GetByID)
			r.Post("/restock", handler.StockHandler.Restock)
			r.Post("/adjustment", handler.StockHandler.Adjustment)
			r.Post("/return", handler.StockHandler.Return)
		})
		// Authentication
		r.Post("/login", handler.AuthHandler.Login)
		r.Post("/register", handler.AuthHandler.Register)
	})

	// Category
	r.Route("/categories", func(r chi.Router) {
		r.Route("/", func(r chi.Router) {
			r.Use(mw.AuthMiddleware())
			r.Use(mw.RequirePermission("super admin", "admin"))
			r.Post("/", handler.CategoryHandler.Create)
			r.Put("/{id}", handler.CategoryHandler.Update)
			r.Delete("/{id}", handler.CategoryHandler.Delete)
		})
		r.Get("/", handler.CategoryHandler.GetAll)
		r.Get("/{id}", handler.CategoryHandler.GetByID)
	})

	// Warehouse
	r.Route("/warehouses", func(r chi.Router) {
		r.Route("/", func(r chi.Router) {
			r.Use(mw.AuthMiddleware())
			r.Use(mw.RequirePermission("super admin", "admin"))
			r.Post("/", handler.WarehouseHandler.Create)
			r.Put("/{id}", handler.WarehouseHandler.Update)
			r.Delete("/{id}", handler.WarehouseHandler.Delete)
		})
		r.Get("/", handler.WarehouseHandler.GetAll)
		r.Get("/{id}", handler.WarehouseHandler.GetByID)
	})

	// Rack
	r.Route("/racks", func(r chi.Router) {
		r.Route("/", func(r chi.Router) {
			r.Use(mw.AuthMiddleware())
			r.Use(mw.RequirePermission("super admin", "admin"))
			r.Post("/", handler.RackHandler.Create)
			r.Put("/{id}", handler.RackHandler.Update)
			r.Delete("/{id}", handler.RackHandler.Delete)
		})
		r.Get("/", handler.RackHandler.GetAll)
		r.Get("/{id}", handler.RackHandler.GetByID)
	})

	// Item
	r.Route("/items", func(r chi.Router) {
		r.Route("/", func(r chi.Router) {
			r.Use(mw.AuthMiddleware())
			r.Use(mw.RequirePermission("super admin", "admin"))
			r.Post("/", handler.ItemHandler.Create)
			r.Put("/{id}", handler.ItemHandler.Update)
			r.Delete("/{id}", handler.ItemHandler.Delete)
		})
		r.Get("/", handler.ItemHandler.GetAll)
		r.Get("/{id}", handler.ItemHandler.GetByID)
	})

	// Sales
	r.Route("/sales", func(r chi.Router) {
		r.Use(mw.AuthMiddleware())
		r.Use(mw.RequirePermission("super admin", "admin", "staff"))
		r.Get("/", handler.SalesHandler.GetAll)
		r.Get("/{id}", handler.SalesHandler.GetByID)
		r.Post("/", handler.SalesHandler.Create)
	})

	// User management
	r.Route("/users", func(r chi.Router) {
		r.Use(mw.AuthMiddleware())
		r.Use(mw.RequirePermission("super admin", "admin"))
		r.Get("/", handler.UserHandler.GetAll)
		r.Get("/{id}", handler.UserHandler.GetByID)
		r.Post("/", handler.UserHandler.Create)
		r.Put("/{id}", handler.UserHandler.UpdateUser)
		r.Delete("/{id}", handler.UserHandler.Delete)
	})

	// Report
	r.Route("/report", func(r chi.Router) {
		r.Use(mw.AuthMiddleware())
		r.Use(mw.RequirePermission("super admin", "admin"))
		r.Get("/", handler.ReportHandler.GetReport)
	})

	// Logout
	r.Route("/logout", func(r chi.Router) {
		r.Use(mw.AuthMiddleware())
		r.Post("/", handler.AuthHandler.Logout)
	})

	return r
}