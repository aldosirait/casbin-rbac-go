package services

import (
	"article-rbac/models"
	"errors"

	"github.com/casbin/casbin/v2"
	"gorm.io/gorm"
)

type ArticleService struct {
	DB       *gorm.DB
	Enforcer *casbin.Enforcer
}

func NewArticleService(db *gorm.DB, enforcer *casbin.Enforcer) *ArticleService {
	return &ArticleService{
		DB:       db,
		Enforcer: enforcer,
	}
}

func (s *ArticleService) CreateArticle(article *models.Article, user models.User) error {
	// Gunakan username, bukan role
	allowed, _ := s.Enforcer.Enforce(user.Username, "articles", "create")
	if !allowed {
		return errors.New("permission denied")
	}

	article.AuthorID = user.ID
	return s.DB.Create(article).Error
}

func (s *ArticleService) GetAllArticles(user models.User) ([]models.Article, error) {
	allowed, _ := s.Enforcer.Enforce(user.Username, "articles", "read")
	if !allowed {
		return nil, errors.New("permission denied")
	}

	var articles []models.Article
	err := s.DB.Preload("Author").Find(&articles).Error
	return articles, err
}

func (s *ArticleService) GetArticleByID(id uint, user models.User) (*models.Article, error) {
	allowed, _ := s.Enforcer.Enforce(user.Username, "articles", "read")
	if !allowed {
		return nil, errors.New("permission denied")
	}

	var article models.Article
	err := s.DB.Preload("Author").First(&article, id).Error
	return &article, err
}

func (s *ArticleService) UpdateArticle(id uint, updates *models.Article, user models.User) error {
	var article models.Article
	if err := s.DB.First(&article, id).Error; err != nil {
		return err
	}

	// Admin can update any article
	if user.Role == "admin" {
		allowed, _ := s.Enforcer.Enforce(user.Username, "articles", "update")
		if allowed {
			return s.DB.Model(&article).Updates(updates).Error
		}
	}

	// Creator can only update their own articles
	if user.Role == "creator" && article.AuthorID == user.ID {
		allowed, _ := s.Enforcer.Enforce(user.Username, "articles_own", "update")
		if allowed {
			return s.DB.Model(&article).Updates(updates).Error
		}
	}

	return errors.New("permission denied")
}

func (s *ArticleService) DeleteArticle(id uint, user models.User) error {
	var article models.Article
	if err := s.DB.First(&article, id).Error; err != nil {
		return err
	}

	// Admin can delete any article
	if user.Role == "admin" {
		allowed, _ := s.Enforcer.Enforce(user.Username, "articles", "delete")
		if allowed {
			return s.DB.Delete(&article).Error
		}
	}

	// Creator can only delete their own articles
	if user.Role == "creator" && article.AuthorID == user.ID {
		allowed, _ := s.Enforcer.Enforce(user.Username, "articles_own", "delete")
		if allowed {
			return s.DB.Delete(&article).Error
		}
	}

	return errors.New("permission denied")
}
