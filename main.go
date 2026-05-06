package main

import (
	"book_inventory/app"
	"book_inventory/auth"
	"book_inventory/db"
	"book_inventory/middleware"

	"github.com/gin-gonic/gin"
)

var router *gin.Engine

func main() {
	conn := db.InitDB()

	router := gin.Default()

	router.LoadHTMLGlob("templates/*")

	handler := app.New(conn)

	//home
	router.GET("/", auth.HomeHandler)

	//login
	router.GET("/login", auth.LoginGetHandler)
	router.POST("/login", auth.LoginPostHandler)
	router.GET("/logout", auth.LogoutHandler)

	//get all books
	router.GET("/books", middleware.AuthValid, handler.GetBooks)

	//get book by id
	router.GET("/books/:id", middleware.AuthValid, handler.GetBookById)

	//add book
	router.GET("/add-book", middleware.AuthValid, handler.AddBookForm)
	router.POST("/books", middleware.AuthValid, handler.PostBook)

	//update book
	router.GET("/update-book", middleware.AuthValid, handler.UpdateBookForm)
	router.PUT("/books/:id", middleware.AuthValid, handler.PutBook)

	//delete book
	router.DELETE("/books/:id", middleware.AuthValid, handler.DeleteBook)

	router.Run(":8080")
}
