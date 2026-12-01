//go:build wireinject
// +build wireinject

package main

import (
	"belajar-golang-restfull-api/app"
	"belajar-golang-restfull-api/controller"
	"belajar-golang-restfull-api/middleware"
	"belajar-golang-restfull-api/repository"
	"belajar-golang-restfull-api/service"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/wire"
	"github.com/julienschmidt/httprouter"
)

var categorySet = wire.NewSet(
	repository.NewCategoryRepository,
	service.NewCategoryService,
	controller.NewCategoryController,
)

func NewValidator() *validator.Validate {
	return validator.New()
}

func InitializedServer() *http.Server {
	wire.Build(
		app.NewDB,
		NewValidator,
		categorySet,
		app.NewRouter,
		wire.Bind(new(http.Handler), new(*httprouter.Router)),
		middleware.NewMiddleware,
		NewServer,
	)
	return nil
}
