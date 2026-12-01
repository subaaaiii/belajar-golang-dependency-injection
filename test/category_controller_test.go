package test

import (
	"belajar-golang-restfull-api/app"
	"belajar-golang-restfull-api/controller"
	"belajar-golang-restfull-api/helper"
	"belajar-golang-restfull-api/middleware"
	"belajar-golang-restfull-api/repository"
	"belajar-golang-restfull-api/service"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

func testDB() *sql.DB {
	db, err := sql.Open("mysql", "root@tcp(localhost:3306)/belajar_golang_restful_api_test")
	helper.PanicIfError(err)

	db.SetMaxIdleConns(5)
	db.SetMaxOpenConns(20)
	db.SetConnMaxLifetime(60 * time.Minute)
	db.SetConnMaxIdleTime(10 * time.Minute)

	return db
}

func setupRouter(db *sql.DB) http.Handler {
	validate := validator.New()
	categoryRepository := repository.NewCategoryRepository()
	categoryService := service.NewCategoryService(categoryRepository, db, validate)
	categoryController := controller.NewCategoryController(categoryService)

	router := app.NewRouter(categoryController)

	return middleware.NewMiddleware(router)
}

func TruncateCategory(db *sql.DB) {
	db.Exec("TRUNCATE category")
}

func TestCreateCategorySuccess(t *testing.T) {
	db := testDB()
	router := setupRouter(db)
	TruncateCategory(db)

	requestBody := strings.NewReader(`{"name" : "fashion"}`)
	request := httptest.NewRequest(http.MethodPost, "http://localhost:8080/api/categories", requestBody)
	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("X-API-Key", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)
	body, _ := io.ReadAll(response.Body)

	var responBody map[string]any

	json.Unmarshal(body, &responBody)
	assert.Equal(t, 200, int(responBody["code"].(float64)))
	assert.Equal(t, "OK", responBody["status"])
	assert.Equal(t, "fashion", responBody["data"].(map[string]any)["name"])
	assert.Equal(t, 1, int((responBody["data"].(map[string]any)["id"]).(float64)))

}
func TestCreateCategoryFailed(t *testing.T) {
	db := testDB()
	router := setupRouter(db)

	requestBody := strings.NewReader(`{"name" : ""}`)
	request := httptest.NewRequest(http.MethodPost, "http://localhost:8080/api/categories", requestBody)
	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("X-API-Key", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 400, response.StatusCode)
	body, _ := io.ReadAll(response.Body)

	var responBody map[string]any

	json.Unmarshal(body, &responBody)
	assert.Equal(t, 400, int(responBody["code"].(float64)))
	assert.Equal(t, "BAD REQUEST", responBody["status"])
	assert.NotNil(t, responBody["data"])

}
func TestUpdateCategorySuccess(t *testing.T) {
	db := testDB()
	router := setupRouter(db)

	requestBody := strings.NewReader(`{"name" : "Gadget"}`)
	request := httptest.NewRequest(http.MethodPut, "http://localhost:8080/api/categories/1", requestBody)
	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("X-API-Key", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)
	body, _ := io.ReadAll(response.Body)

	var responBody map[string]any

	json.Unmarshal(body, &responBody)
	assert.Equal(t, 200, int(responBody["code"].(float64)))
	assert.Equal(t, "OK", responBody["status"])
	assert.Equal(t, "Gadget", responBody["data"].(map[string]any)["name"])
}

func TestUpdateCategory(t *testing.T) {
	for _, test := range testUpdateData {
		t.Run(test.test, func(t *testing.T) {
			db := testDB()
			router := setupRouter(db)

			requestBody := strings.NewReader(fmt.Sprintf(`{"name": "%s"}`, test.name))
			request := httptest.NewRequest(http.MethodPut, "http://localhost:8080/api/categories/"+test.id, requestBody)
			request.Header.Add("Content-Type", "application/json")
			request.Header.Add("X-API-Key", "RAHASIA")

			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			response := recorder.Result()
			assert.Equal(t, test.code, response.StatusCode)
			body, _ := io.ReadAll(response.Body)

			var responBody map[string]any

			json.Unmarshal(body, &responBody)
			assert.Equal(t, test.code, int(responBody["code"].(float64)))
			assert.Equal(t, test.status, responBody["status"])
		})
	}

}

func TestGetCategory(t *testing.T) {
	for _, test := range testGetData {
		t.Run(test.test, func(t *testing.T) {
			db := testDB()
			router := setupRouter(db)

			request := httptest.NewRequest(http.MethodGet, "http://localhost:8080/api/categories/"+test.id, nil)
			request.Header.Add("Content-Type", "application/json")
			request.Header.Add("X-API-Key", "RAHASIA")

			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			response := recorder.Result()
			assert.Equal(t, test.code, response.StatusCode)
			body, _ := io.ReadAll(response.Body)

			var responBody map[string]any

			json.Unmarshal(body, &responBody)
			assert.Equal(t, test.code, int(responBody["code"].(float64)))
			assert.Equal(t, test.status, responBody["status"])
		})
	}
}

func TestListCategorySuccess(t *testing.T) {
	db := testDB()
	router := setupRouter(db)

	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080/api/categories", nil)
	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("X-API-Key", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)
	body, _ := io.ReadAll(response.Body)

	var responBody map[string]any

	json.Unmarshal(body, &responBody)
	assert.Equal(t, 200, int(responBody["code"].(float64)))
	assert.Equal(t, "OK", responBody["status"])
	assert.NotNil(t, responBody["data"])
}
func TestDeleteCategory(t *testing.T) {
	for _, test := range testDeleteData {
		t.Run(test.test, func(t *testing.T) {
			db := testDB()
			router := setupRouter(db)

			request := httptest.NewRequest(http.MethodDelete, "http://localhost:8080/api/categories/"+test.id, nil)
			request.Header.Add("Content-Type", "application/json")
			request.Header.Add("X-API-Key", "RAHASIA")

			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			response := recorder.Result()
			assert.Equal(t, test.code, response.StatusCode)
			body, _ := io.ReadAll(response.Body)

			var responBody map[string]any

			json.Unmarshal(body, &responBody)
			assert.Equal(t, test.code, int(responBody["code"].(float64)))
			assert.Equal(t, test.status, responBody["status"])
		})
	}

}

func TestUnauthorized(t *testing.T) {
	db := testDB()
	router := setupRouter(db)
	TruncateCategory(db)

	requestBody := strings.NewReader(`{"name" : "fashion"}`)
	request := httptest.NewRequest(http.MethodPost, "http://localhost:8080/api/categories", requestBody)
	request.Header.Add("Content-Type", "application/json")
	// request.Header.Add("X-API-Key", "RAHASIA")

	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 401, response.StatusCode)
	body, _ := io.ReadAll(response.Body)

	var responBody map[string]any

	json.Unmarshal(body, &responBody)
	assert.Equal(t, 401, int(responBody["code"].(float64)))
	assert.Equal(t, "UNAUTHORIZED", responBody["status"])
	assert.Nil(t, responBody["data"])
}
