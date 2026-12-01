package main

import (
	"belajar-golang-restfull-api/helper"
	"belajar-golang-restfull-api/middleware"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

func NewServer(authMiddleware *middleware.Middleware) *http.Server {
	return &http.Server{
		Addr:    "localhost:8080",
		Handler: authMiddleware,
	}
}

func main() {
	// db := app.NewDB()
	// validate := validator.New()
	// categoryRepository := repository.NewCategoryRepository()
	// categoryService := service.NewCategoryService(categoryRepository, db, validate)
	// categoryController := controller.NewCategoryController(categoryService)

	// router := app.NewRouter(categoryController)

	// gunakan go run . untuk menjalankan

	server := InitializedServer()

	err := server.ListenAndServe()
	helper.PanicIfError(err)
}
