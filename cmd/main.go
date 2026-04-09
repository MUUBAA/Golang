package main

import (
	"github.com/burakorkmez/react_go_tutorial/config"
	_ "github.com/burakorkmez/react_go_tutorial/docs"
	"github.com/burakorkmez/react_go_tutorial/internal/delivery/http"
	"github.com/burakorkmez/react_go_tutorial/internal/middleware"
	"github.com/burakorkmez/react_go_tutorial/internal/repository"
	"github.com/burakorkmez/react_go_tutorial/internal/usecase"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/swagger"
)

// @title Employee API
// @version 1.0
// @description Employee CRUD API using Go + Fiber
// @host 192.168.0.230:3000
// @BasePath /
// @title Employee API
// @version 1.0
// @description Employee CRUD + File Upload API

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {

	app := fiber.New()

	app.Use(middleware.LoggerMiddleware())
	
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE",
	}))

	config.ConnectDB()

	app.Get("/swagger/*", swagger.HandlerDefault)
	

	app.Post("/employees", middleware.JWTMiddleware(), http.CreateEmployee)
	app.Get("/employees", middleware.JWTMiddleware(), http.GetEmployees)
	app.Put("/employees/:id", middleware.JWTMiddleware(), http.UpdateEmployee)
	app.Delete("/employees/:id", middleware.JWTMiddleware(), http.DeleteEmployee)
	app.Post("/upload", middleware.JWTMiddleware(), http.UploadFile)
	app.Get("/download/:filename", middleware.JWTMiddleware(), http.DownloadFile)
	app.Get("/view/:filename", middleware.JWTMiddleware(), http.ViewFile)
	

	authRepo := repository.AuthRepository{
		DB: config.DB,
	}

	authUsecase := usecase.AuthUsecase{
		Repo: &authRepo,
	}	

	authHandler := http.AuthHandler{
		Usecase: &authUsecase,
	}

	employeeRepo := repository.EmployeeRepository{
		DB: config.DB,
	}

	employeeUsecase := usecase.EmployeeUsecase{
		Repo: &employeeRepo,
	}

	employeeHandler := http.EmployeeHandler{
		Usecase: &employeeUsecase,
	}

	app.Get("/employees/xml", employeeHandler.GetEmployeesXML)

	app.Post("/login", authHandler.Login)
	app.Post("/register", authHandler.Register)

	app.Listen(":3000")

}
