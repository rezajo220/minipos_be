package main

import (
	"mini-pos/config"
	"mini-pos/internal/domain"
	"mini-pos/internal/handler"
	"mini-pos/internal/handler/middleware"
	"mini-pos/internal/repository/postgres"
	"mini-pos/internal/usecase"
	"mini-pos/pkg/token"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	cfg := config.LoadConfig()
	db, err := config.InitDB(cfg)
	if err != nil {
		panic("DB connection failed")
	}
	token.InitJWT(cfg.JWTSecret)

	db.AutoMigrate(
		&domain.User{},
		&domain.Material{},
		&domain.Menu{},
		&domain.BOM{},
		&domain.Order{},
		&domain.OrderItem{},
	)

	br := postgres.NewBOMRepository(db)

	ur := postgres.NewUserRepository(db)
	mr := postgres.NewMaterialRepository(db)
	menur := postgres.NewMenuRepository(db)

	uu := usecase.NewUserUsecase(ur)
	mu := usecase.NewMaterialUsecase(mr)
	menuu := usecase.NewMenuUsecase(menur, br)
	ou := usecase.NewOrderUsecase(
		db,
		postgres.NewOrderRepository(db),
		postgres.NewMenuRepository(db),
		postgres.NewMaterialRepository(db),
	)

	uh := handler.NewUserHandler(uu)
	mh := handler.NewMaterialHandler(mu)
	menuh := handler.NewMenuHandler(menuu)
	oh := handler.NewOrderHandler(ou)

	app := fiber.New()
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:  "*",
		AllowMethods:  "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:  "Origin,Content-Type,Accept,Authorization",
		ExposeHeaders: "Content-Length,Authorization",
	}))

	app.Post("/register", uh.Register)
	app.Post("/login", uh.Login)

	api := app.Group("/api", middleware.AuthMiddleware())
	{
		api.Post("/staff", middleware.AdminOrCashierOnly(), uh.AddStaff)
		//MATERIALS
		api.Post("/materials", middleware.AdminOrCashierOnly(), mh.Create)
		api.Get("/materials", mh.GetAll)
		api.Get("/materials/:id", mh.GetByID)
		api.Put("/materials/:id", middleware.AdminOrCashierOnly(), mh.Update)
		api.Delete("/materials/:id", middleware.AdminOrCashierOnly(), mh.Delete)
		//MENUS
		api.Post("/menus", middleware.AdminOrCashierOnly(), menuh.Create)
		api.Get("/menus", menuh.GetAll)
		api.Get("/menus/:id", menuh.GetByID)
		api.Put("/menus/:id", middleware.AdminOrCashierOnly(), menuh.Update)
		api.Delete("/menus/:id", middleware.AdminOrCashierOnly(), menuh.Delete)
		api.Put("/menus/:id/bom", middleware.AdminOrCashierOnly(), menuh.SetBOM)
		//ORDER
		api.Post("/orders", oh.Create)
		api.Get("/orders", oh.GetOrders)
	}

	app.Listen(":" + cfg.ServerPort)
}
