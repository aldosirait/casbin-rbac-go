package handlers

import (
	"article-rbac/models"
	"article-rbac/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	Service *services.ArticleService
}

func NewArticleHandler(service *services.ArticleService) *ArticleHandler {
	return &ArticleHandler{Service: service}
}

func (h *ArticleHandler) CreateArticle(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	var article models.Article
	if err := c.ShouldBindJSON(&article); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Service.CreateArticle(&article, user); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": article})
}

func (h *ArticleHandler) GetAllArticles(c *gin.Context) {
	user := c.MustGet("user").(models.User)

	articles, err := h.Service.GetAllArticles(user)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": articles})
}

func (h *ArticleHandler) GetArticle(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	id, _ := strconv.Atoi(c.Param("id"))

	article, err := h.Service.GetArticleByID(uint(id), user)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": article})
}

func (h *ArticleHandler) UpdateArticle(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	id, _ := strconv.Atoi(c.Param("id"))

	var updates models.Article
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Service.UpdateArticle(uint(id), &updates, user); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Article updated successfully"})
}

func (h *ArticleHandler) DeleteArticle(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.Service.DeleteArticle(uint(id), user); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Article deleted successfully"})
}
