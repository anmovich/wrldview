package transport

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/anmovich/wrldview/internal/errs"
	"github.com/gin-gonic/gin"
)

const maxFileSize = 5 * 1024 * 1024

func (h Handler) UploadCover(c *gin.Context) {
	id, err := strconv.Atoi(c.Request.URL.Query().Get("id"))
	userID, _ := c.MustGet("userID").(int)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"err": "No id",
		})
		return
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		slog.Error(err.Error())
		return
	}
	if fileHeader.Size > maxFileSize {
		c.JSON(http.StatusBadRequest, gin.H{
			"err": "size need to be < 5MiB",
		})
		return
	}
	if fileHeader == nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		slog.Error(errors.New("file header nil").Error())
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		slog.Error(err.Error())
		return
	}
	err = h.serv.UploadCover(file, id, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"err": "Unsupported type",
		})
		return
	}
	c.JSON(http.StatusCreated, gin.H{})
}

func (h Handler) GETCover(c *gin.Context) {
	id, err := strconv.Atoi(c.Request.URL.Query().Get("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"err": "no id",
		})
		return
	}
	cover, err := h.serv.GetCover(id)
	if err != nil {
		if err == errs.ErrNoCover {
			slog.Error(errs.ErrNoCover.Error())
			c.JSON(http.StatusBadRequest, gin.H{
				"err": errs.ErrNoCover.Error(),
			})
			return
		}
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}
	c.DataFromReader(
		http.StatusAccepted,
		*cover.Size,
		*cover.ContentType,
		cover.Body,
		nil,
	)
}

func (h Handler) DeleteCover(c *gin.Context) {
	id, err := strconv.Atoi(c.Request.URL.Query().Get("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"err": "no id",
		})
		return
	}
	err = h.serv.DeleteCover(id)
	if err == errs.ErrNoCover {
		c.JSON(http.StatusBadRequest, gin.H{
			"err": errs.ErrNoCover.Error(),
		})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{})
}
