package auth

import (
	"book_inventory/models"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

func HomeHandler(c *gin.Context) {
	c.Redirect(http.StatusMovedPermanently, "/login")
}

func LoginGetHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{"content": ""})
}

func LoginPostHandler(c *gin.Context) {
	var credential models.Login
	err := c.Bind(&credential) //masukkan nilai dari json ke objek credential

	if err != nil {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{"content": "Username/password is invalid request"})
		return
	}

	if credential.Username != models.USER || credential.Password != models.PASSWORD {
		c.HTML(http.StatusBadRequest, "login.html", gin.H{"content": "Username/password is invalid"})
		return
	}

	//token
	claim := jwt.StandardClaims{
		ExpiresAt: time.Now().Add(time.Minute * 5).Unix(),
		Issuer:    "book inventory",
		IssuedAt:  time.Now().Unix(),
	}

	sign := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)
	token, err := sign.SignedString([]byte(models.SECRET))

	if err != nil {
		c.HTML(http.StatusInternalServerError, "login.html", gin.H{"content": "Error generating token"})
		return
	}

	//jika sukses create token
	q := url.Values{}
	q.Set("auth", token)
	location := url.URL{Path: "/books", RawQuery: q.Encode()}
	c.Redirect(http.StatusSeeOther, location.RequestURI())
}

func LogoutHandler(c *gin.Context) {
	c.Redirect(http.StatusSeeOther, "/login")
}
