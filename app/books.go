package app

import (
	"book_inventory/models"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetBooks(c *gin.Context) {
	var books []models.Books

	h.DB.Find(&books)

	c.HTML(http.StatusOK, "index.html", gin.H{
		"title":   "Home page",
		"payload": books,
		"auth":    c.Query("auth"),
	})
}

func (h *Handler) GetBookById(c *gin.Context) {
	bookId := c.Param("id")

	var book models.Books

	if h.DB.First(&book, bookId).RecordNotFound() {
		c.AbortWithStatus(http.StatusNotFound)
	}

	c.HTML(http.StatusOK, "book.html", gin.H{
		"title":   book.Title,
		"payload": book,
		"auth":    c.Query("auth"), //butuh auth karena butuh jwt untuk akses setiap endpoint
	})
}

func (h *Handler) AddBookForm(c *gin.Context) {
	c.HTML(http.StatusOK, "form_book.html", gin.H{
		"title": "Add Book",
		"auth":  c.Query("auth"),
	})
}

func (h *Handler) PostBook(c *gin.Context) {
	var book models.Books

	c.Bind(&book)

	h.DB.Create(&book)

	token := c.PostForm("auth")
	if token == "" {
		token = c.Query("auth")
	}

	c.Redirect(http.StatusSeeOther, fmt.Sprintf("/books?auth=%s", token))
}

func (h *Handler) UpdateBookForm(c *gin.Context) {
	var book models.Books

	bookId := c.Query("id")

	if h.DB.Find(&book, bookId).RecordNotFound() {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Not found",
		})
	}

	c.HTML(http.StatusOK, "form_book.html", gin.H{
		"title":   "Update Book",
		"payload": book,
		"auth":    c.Query("auth"),
	})
}

func (h *Handler) PutBook(c *gin.Context) {
	var book models.Books

	bookId := c.Param("id")

	if h.DB.Find(&book, bookId).RecordNotFound() {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Not found",
		})
	}

	var reqBook = book

	c.Bind(&reqBook)

	h.DB.Model(&book).Where("id=?", bookId).Update(reqBook)

	token := c.PostForm("auth")
	if token == "" {
		token = c.Query("auth")
	}

	c.Redirect(http.StatusSeeOther, fmt.Sprintf("/books/%s?auth=%s", bookId, token))
}

func (h *Handler) DeleteBook(c *gin.Context) {
	var book models.Books

	bookId := c.Param("id")

	if h.DB.Find(&book, bookId).RecordNotFound() {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "not found",
		})
	}

	h.DB.Delete(&book, bookId)

	token := c.PostForm("auth")
	if token == "" {
		token = c.Query("auth")
	}

	c.Redirect(http.StatusSeeOther, fmt.Sprintf("/books?auth=%s", token))
}
