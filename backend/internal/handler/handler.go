package handler

import (
	"net/http"
	"simple-knowledge-hub/internal/middleware" // インポートパス修正
	"simple-knowledge-hub/internal/model"      // インポートパス修正
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Handler struct {
	DB *gorm.DB
}

// サインアップ
func (h *Handler) Register(c *gin.Context) {
	var input model.AuthInput // model パッケージの構造体を使用
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "入力形式が正しくありません"})
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), 10)
	user := model.User{Email: input.Email, Password: string(hash)}
	
	if err := h.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "既に登録されているメールアドレスです"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "登録完了"})
}

// ログイン
func (h *Handler) Login(c *gin.Context) {
	var input model.AuthInput
	var user model.User
	c.ShouldBindJSON(&input)

	if err := h.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "認証失敗"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "認証失敗"})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})
	t, _ := token.SignedString(middleware.SecretKey) // middleware パッケージの変数を使用
	c.JSON(http.StatusOK, gin.H{"token": t, "user_id": user.ID})
}

// 記事一覧
func (h *Handler) GetArticles(c *gin.Context) {
	var articles []model.Article
	h.DB.Preload("User").Order("created_at desc").Find(&articles)
	c.JSON(http.StatusOK, articles)
}

// 記事作成
func (h *Handler) CreateArticle(c *gin.Context) {
	var article model.Article
	if err := c.ShouldBindJSON(&article); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	article.UserID = c.MustGet("user_id").(uint)

	h.DB.Create(&article)
	c.JSON(http.StatusOK, article)
}

// 記事削除
func (h *Handler) DeleteArticle(c *gin.Context) {
	id := c.Param("id")
	userID := c.MustGet("user_id").(uint)

	var article model.Article
	if err := h.DB.First(&article, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "記事が見つかりません"})
		return
	}

	if article.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "削除権限がありません"})
		return
	}

	h.DB.Delete(&article)
	c.JSON(http.StatusOK, gin.H{"message": "削除しました"})
}