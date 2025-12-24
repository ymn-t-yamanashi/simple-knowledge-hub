package main

import (
	"simple-knowledge-hub/internal/handler"
	"simple-knowledge-hub/internal/middleware"
	"simple-knowledge-hub/internal/model"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// DB接続
	db, err := gorm.Open(sqlite.Open("hub.db"), &gorm.Config{})
	if err != nil {
		panic("DB接続に失敗しました")
	}

	// Phoenix の Migration 相当
	db.AutoMigrate(&model.User{}, &model.Article{})

	// ハンドラの初期化 (model パッケージではなく handler パッケージの構造体を使用)
	h := &handler.Handler{DB: db}
	
	r := gin.Default()

	// CORS設定 (Phoenix の Plug 相当)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, DELETE")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	api := r.Group("/api")
	{
		api.POST("/register", h.Register)
		api.POST("/login", h.Login)
		api.GET("/articles", h.GetArticles)

		auth := api.Group("/")
		// ミドルウェアの適用 (middleware パッケージの関数を呼び出し)
		auth.Use(middleware.AuthRequired())
		{
			auth.POST("/articles", h.CreateArticle)
			auth.DELETE("/articles/:id", h.DeleteArticle)
		}
	}

	r.Run(":8080")
}