package transport

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/anmovich/wrldview/internal/models"
	"github.com/anmovich/wrldview/internal/validator"
	"github.com/gin-gonic/gin"
)

func (h Handler) NewBook(c *gin.Context) {
	var book models.Book

	if err := json.NewDecoder(c.Request.Body).Decode(&book); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		slog.Error("handler Error in NewBook, " + err.Error())
		return
	}
	if err := validator.BookValidate(book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		slog.Info(err.Error())
		return
	}

	token, err := GetToken(c)
	if err != nil {
		return
	}
	id, err := h.serv.NewBook(book, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"ID": id,
	})
	fmt.Println(book)
}

func (h Handler) PATCHBook(c *gin.Context) {
	idstring := c.Request.URL.Query().Get("id")
	slog.Info(idstring)
	id, err := strconv.Atoi(idstring)
	if err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Wrong id type",
		})
		return
	}

	userID, _ := c.MustGet("userID").(int)

	var book models.UpdateBook

	err = json.NewDecoder(c.Request.Body).Decode(&book)
	if err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	err = h.serv.PatchBook(book, id, userID)
	if err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

func (h Handler) GetBook(c *gin.Context) {
	rawID := c.Request.URL.Query().Get("id")
	id, err := strconv.Atoi(rawID)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"err": "bad id",
		})
	}
	book, err := h.serv.GetBook(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"err": "no such id in base",
		})
		return
	}

	c.JSON(http.StatusAccepted, book)
}

func (h Handler) DeleteBook(c *gin.Context) {
	idstring := c.Request.URL.Query().Get("id")
	id, err := strconv.Atoi(idstring)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"err": "bad id",
		})
	}

	err = h.serv.DeleteBook(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"err": "no id in base",
		})
	}
}

func GetToken(c *gin.Context) (string, error) {
	token, err := c.Cookie("Authorization")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{})
		slog.Info(err.Error())
		return "", err
	}
	return token, err
}
