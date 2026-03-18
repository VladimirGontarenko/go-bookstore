package routes

import (
	"github.com/VladimirGontarenko/go-bookstore/pkg/controllers"
	"github.com/gorilla/mux"
)

var RegisterBookStoreRoutes = func(router *mux.Router) {
	router.HandleFunc("/api/v1/book/", controllers.CreateBook).Methods("POST")
	router.HandleFunc("/api/v1/book", controllers.GetBook).Methods("GET")
	router.HandleFunc("/api/v1/book/{bookId}", controllers.GetBookById).Methods("GET")
	router.HandleFunc("/api/v1/book/{bookId}", controllers.UpdateBook).Methods("PUT")
	router.HandleFunc("/api/v1/book/{bookId}", controllers.DeleteBook).Methods("DELETE")
}
