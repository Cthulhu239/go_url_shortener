package handlers

import (
	"fmt"
	"net/http"

	"github.com/Cthulhu239/go_url_shortener/internal/repository"
	"github.com/Cthulhu239/go_url_shortener/internal/service"
	"github.com/gin-gonic/gin"
)

type URLService struct {
	repo *repository.URLRepository
}

func NewURLService(repo *repository.URLRepository) *URLService {
	return &URLService{
		repo: repo,
	}
}

type ShortenRequest struct {
	LongURL string `json:"long_url"`
}

type RedirectRequest struct {
	ShortURL string `json:"short_url"`
}

func ShortenUrl(r *URLService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var long_url ShortenRequest
		err := c.ShouldBindJSON(&long_url)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid Request",
			})
			return
		}
		id, err := r.repo.InsertURL(long_url.LongURL)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error while inserting long url",
			})
			return
		}
		short_url := service.Base62_encode(id)
		url, err := r.repo.CreateShortURL(id, short_url)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error while creating short url",
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"url": url,
		})
	}
}

func RedirectURL(r *URLService) gin.HandlerFunc {
	return func(c *gin.Context) {
		url := c.Param("short_url")
		if url == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "empty field",
			})
			return
		}

		long_url, err := r.repo.GetLongURLByShortURL(url)
		if err != nil {
			fmt.Println("DB ERROR:", err)

			c.JSON(http.StatusNotFound, gin.H{
				"error": "invalid short url",
			})
			return
		}

		err1 := r.repo.IncreaseVisit(url)
		if err1 != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to increase count",
			})
			return
		}

		c.Redirect(http.StatusFound, long_url)
	}
}

func TestHandler() gin.HandlerFunc{
	return func(c *gin.Context){
		c.JSON(http.StatusOK,gin.H{
			"in":"test",
		})
	}
}
