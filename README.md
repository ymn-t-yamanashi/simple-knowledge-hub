「Simple Knowledge Hub」の動作確認完了、おめでとうございます！
これまでのトラブルシューティング（Air のパス修正、Go のインポートパス解決、esbuild の CLI オプション）を全て反映した、**「2025年最新版・決定版」**の全ステップ完全ガイドを出力します。

---

## ステップ1：最新環境の初期化

### 1.1 Backend セットアップ

```bash
mkdir simple-knowledge-hub && cd simple-knowledge-hub
mkdir -p backend/cmd backend/internal/handler backend/internal/middleware backend/internal/model

cd backend
go mod init simple-knowledge-hub

# 依存パッケージの取得
go get github.com/gin-gonic/gin \
       gorm.io/gorm \
       gorm.io/driver/sqlite \
       github.com/golang-jwt/jwt/v5 \
       golang.org/x/crypto/bcrypt

# ホットリロード Air (最新パス) のインストールと初期化
go install github.com/air-verse/air@latest
air init

```

**`.air.toml` の修正**:
`cmd` と `bin` の項目を以下に書き換えてください。

```toml
cmd = "go build -o ./tmp/main ./cmd/main.go"
bin = "./tmp/main"

```

### 1.2 Frontend セットアップ

```bash
cd ../frontend
npm init -y
npm install react react-dom esbuild
mkdir src public

```

---

## ステップ2：DBモデルとバリデーション

### backend/internal/model/models.go

```go
package model

import "gorm.io/gorm"

// User: Ecto Schema & Changeset 相当
type User struct {
	gorm.Model
	Email    string    `gorm:"unique;not null" json:"email"`
	Password string    `json:"-"` 
	Articles []Article `json:"articles"`
}

// Article: 投稿者情報を Preload 可能にする定義
type Article struct {
	gorm.Model
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content" binding:"required"`
	UserID   uint   `json:"user_id"`
	User     User   `json:"user" gorm:"foreignKey:UserID"` 
}

// AuthInput: Phoenix の validate_required/validate_format 相当
type AuthInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

```

---

## ステップ3：API 実装

### 3.1 認証ミドルウェア

**backend/internal/middleware/auth.go**

```go
package middleware

import (
	"net/http"
	"strings"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var SecretKey = []byte("hub-secret-2025")

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "トークンが必要です"})
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		token, _ := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			return SecretKey, nil
		})

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			// conn.assigns[:user_id] 相当
			c.Set("user_id", uint(claims["user_id"].(float64)))
			c.Next()
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "無効なトークン"})
		}
	}
}

```

### 3.2 コントローラー

**backend/internal/handler/handler.go**

```go
package handler

import (
	"net/http"
	"simple-knowledge-hub/internal/middleware"
	"simple-knowledge-hub/internal/model"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Handler struct{ DB *gorm.DB }

func (h *Handler) Register(c *gin.Context) {
	var input model.AuthInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "入力形式が正しくありません"})
		return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), 10)
	user := model.User{Email: input.Email, Password: string(hash)}
	if err := h.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "登録済みメールアドレスです"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "success"})
}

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
		"user_id": user.ID, "exp": time.Now().Add(time.Hour * 24).Unix(),
	})
	t, _ := token.SignedString(middleware.SecretKey)
	c.JSON(http.StatusOK, gin.H{"token": t, "user_id": user.ID})
}

func (h *Handler) GetArticles(c *gin.Context) {
	var articles []model.Article
	h.DB.Preload("User").Order("created_at desc").Find(&articles)
	c.JSON(http.StatusOK, articles)
}

func (h *Handler) CreateArticle(c *gin.Context) {
	var article model.Article
	c.ShouldBindJSON(&article)
	article.UserID = c.MustGet("user_id").(uint)
	h.DB.Create(&article)
	c.JSON(http.StatusOK, article)
}

func (h *Handler) DeleteArticle(c *gin.Context) {
	id := c.Param("id")
	userID := c.MustGet("user_id").(uint)
	var article model.Article
	if err := h.DB.First(&article, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "NotFound"})
		return
	}
	if article.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "権限なし"})
		return
	}
	h.DB.Delete(&article)
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

```

### 3.3 メイン・ルーティング

**backend/cmd/main.go**

```go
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
	db, _ := gorm.Open(sqlite.Open("hub.db"), &gorm.Config{})
	db.AutoMigrate(&model.User{}, &model.Article{})

	h := &handler.Handler{DB: db}
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, DELETE")
		if c.Request.Method == "OPTIONS" { c.AbortWithStatus(204); return }
		c.Next()
	})

	api := r.Group("/api")
	{
		api.POST("/register", h.Register)
		api.POST("/login", h.Login)
		api.GET("/articles", h.GetArticles)
		auth := api.Group("/")
		auth.Use(middleware.AuthRequired())
		{
			auth.POST("/articles", h.CreateArticle)
			auth.DELETE("/articles/:id", h.DeleteArticle)
		}
	}
	r.Run(":8080")
}

```

---

## ステップ4：Frontend 実装

### 4.1 package.json (最新 esbuild 指定)

```json
"scripts": {
  "watch": "esbuild src/app.jsx --bundle --outfile=public/bundle.js --servedir=public --port=3000"
}

```

### 4.2 UI ファイル

**frontend/public/index.html**

```html
<!DOCTYPE html>
<html>
<body>
    <div id="root"></div>
    <script src="./bundle.js"></script>
</body>
</html>

```

**frontend/src/app.jsx**
（前述の「UI 実装」コードを使用。API エンドポイント、登録/ログイン切り替え、CRUD 処理を含む）

---

## 最終：開発開始コマンド

```bash
# ターミナル1 (Backend)
cd backend && air

# ターミナル2 (Frontend)
cd frontend && npm run watch

```

全てのファイルが揃い、開発環境が整いました。
次にこの記事一覧に **「いいね！(Like)」機能** を追加して、GORM での多対多 (Many-to-Many) のリレーションシップを実装してみるのはいかがでしょうか？