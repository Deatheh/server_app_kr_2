package handler

import (
	"ServerAppKR2/utils"
	"crypto/rsa"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Handler struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
}

func NewHandler(privateKey *rsa.PrivateKey, publicKey *rsa.PublicKey) *Handler {
	return &Handler{privateKey: privateKey, publicKey: publicKey}
}

func (h *Handler) InitRoutes() *gin.Engine {
	r := gin.Default()
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
	r.POST("/create_user", h.HandleCreateUser)
	r.GET("/product/:product_id", h.HandleFindProduct)
	r.GET("/products/search", h.HandleFindProductsByFilters)
	r.POST("/login", h.HandleLogin)
	r.GET("/user", h.HandleGetUser)
	r.POST("/best_login", h.HandleBestLogin)
	r.GET("/profile", h.HandleGetProfile)

	headersGroup := r.Group("/")
	headersGroup.Use(h.Middleware)
	{
		headersGroup.GET("/headers", h.HandleHeaders)
		headersGroup.GET("/info", h.HandleInfo)
	}

	return r
}

type User struct {
	Name         string `json:"name" example:"Даня"`
	Email        string `json:"email" example:"example@ya.ru"`
	Age          *int   `json:"age,omitempty" example:"18"`
	IsSubscribed *bool  `json:"is_subscribed,omitempty" example:"true"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// HandleCreateUser
// @Summary      Создание пользователя
// @Accept 		 json
// @Produce      json
// @Param		 data body User true "Данные пользователя"
// @Success      200 {object} User "Успешный ответ"
// @Failure      400 {object} ErrorResponse "Некорректный запрос"
// @Router       /create_user [post]
func (h *Handler) HandleCreateUser(c *gin.Context) {
	var userInfo User
	err := c.BindJSON(&userInfo)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error getting request data: invalid request body"})
		return
	}

	if userInfo.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error getting request data: empty name"})
		return
	}

	if userInfo.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error getting request data: empty email"})
		return
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(userInfo.Email) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error getting request data: wrong email"})
		return
	}

	if userInfo.Age != nil && *userInfo.Age < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error getting request data: wrong age"})
		return
	}

	c.JSON(http.StatusOK, userInfo)
}

type Product struct {
	ProductId int     `json:"product_id" example:"123"`
	Name      string  `json:"name" example:"Smartphone"`
	Category  string  `json:"category" example:"Electronics"`
	Price     float32 `json:"price" example:"599.99"`
}

var Products = []Product{
	{
		ProductId: 123,
		Name:      "Smartphone",
		Category:  "Electronics",
		Price:     599.99,
	},
	{
		ProductId: 456,
		Name:      "Phone Case",
		Category:  "Accessories",
		Price:     19.99,
	},
	{
		ProductId: 789,
		Name:      "Iphone",
		Category:  "Electronics",
		Price:     1299.99,
	},
	{
		ProductId: 101,
		Name:      "Headphones",
		Category:  "Accessories",
		Price:     99.99,
	},
	{
		ProductId: 202,
		Name:      "Smartwatch",
		Category:  "Electronics",
		Price:     299.99,
	},
}

// HandleFindProduct
// @Summary      Получение продукта по id
// @Produce      json
// @Param        product_id  path      int true "ID продукта" example(1)
// @Success      200 {object} Product "Успешный ответ"
// @Failure      400 {object} ErrorResponse "Некорректный запрос"
// @Failure      404 {object} ErrorResponse "Продукт не найден"
// @Router       /product/{product_id} [get]
func (h *Handler) HandleFindProduct(c *gin.Context) {
	idStr := c.Param("product_id")
	if idStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error parsing user data: empty product_id"})
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error parsing user data: product_id is not a number"})
		return
	}
	if id < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error parsing user data: invalid product_id"})
		return
	}
	for _, p := range Products {
		if p.ProductId == id {
			c.JSON(http.StatusOK, p)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "error user data: product not found"})
}

// HandleFindProductsByFilters
// @Summary      Получение продукта по фильтрам
// @Produce      json
// @Param keyword query string true "Часть названия продукта" example("Smartph")
// @Param category query string false "категория товара" example("Electronics")
// @Param limit query string false "Макисмальное количество выведенных записей" example("10")
// @Success      200 {object} []Product "Успешный ответ"
// @Failure      400 {object} ErrorResponse "Некорректный запрос"
// @Failure      404 {object} ErrorResponse "Продукт не найден"
// @Router       /products/search [get]
func (h *Handler) HandleFindProductsByFilters(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error parsing user data: empty keyword"})
		return
	}
	category := c.Query("category")
	limitStr := c.Query("limit")
	limit := 10
	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "error parsing user data: limit is not a number"})
			return
		}
		if l <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "error parsing user data: invalid limit"})
			return
		}
		limit = l
	}
	ans := []Product{}
	count := 0
	for _, p := range Products {
		if strings.Contains(p.Name, keyword) && (category == "" || p.Category == category) && (count < limit) {
			ans = append(ans, p)
			count++
		}
	}
	if len(ans) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "error user data: product not found"})
		return
	}
	c.JSON(http.StatusOK, ans)
}

type UserInfo struct {
	Uuid     uuid.UUID `json:"uuid" example:"abc123xyz456"`
	Username string    `json:"username" example:"user123"`
	Password string    `json:"password" example:"password123"`
}

type UserReg struct {
	Username string `json:"username" example:"user123"`
	Password string `json:"password" example:"password123"`
}

var users = []UserInfo{
	{
		Uuid:     uuid.New(),
		Username: "men",
		Password: "12345678",
	},
	{
		Uuid:     uuid.New(),
		Username: "woman",
		Password: "87654321",
	},
	{
		Uuid:     uuid.New(),
		Username: "qwerty",
		Password: "qwerty",
	},
}

// HandleLogin
// @Summary      Авторизация
// @Accept 		 json
// @Produce      json
// @Param		 data body UserReg true "Данные пользователя"
// @Success      200 {object} string "Успешный ответ"
// @Failure      400 {object} ErrorResponse "Некорректный запрос"
// @Failure      401 {object} ErrorResponse "Не удалось авторизироваться"
// @Failure      404 {object} ErrorResponse "Пользователь не найден"
// @Router       /login [post]
func (h *Handler) HandleLogin(c *gin.Context) {
	var userInfo UserReg
	err := c.BindJSON(&userInfo)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error getting request data: invalid request body"})
		return
	}

	if userInfo.Username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error getting request data: empty username"})
		return
	}

	if userInfo.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error getting request data: empty password"})
		return
	}

	for _, u := range users {
		if u.Username == userInfo.Username {
			if u.Password == userInfo.Password {
				c.SetCookie("session_token", u.Uuid.String(), 0, "", "", false, true)
				c.JSON(http.StatusOK, u.Uuid.String())
				return
			}
			c.JSON(http.StatusUnauthorized, gin.H{"error": "error user data: incorrect password"})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "error user data: user not found"})
}

// HandleGetUser
// @Summary      Информация о пользователя
// @Success      200 {object} string "Успешный ответ"
// @Failure      401 {object} ErrorResponse "Не удалось авторизироваться"
// @Failure      404 {object} ErrorResponse "Пользователь не найден"
// @Router       /user [get]
func (h *Handler) HandleGetUser(c *gin.Context) {
	uuid, err := c.Cookie("session_token")
	if err != nil {
		if err == http.ErrNoCookie {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "error parsing user data: cookies not found"})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": "error parsing user data: error getting cookie"})
	}

	for _, u := range users {
		if u.Uuid.String() == uuid {
			c.JSON(http.StatusOK, u)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "error user data: user not found"})
}

// HandleBestLogin
// @Summary      Авторизация
// @Accept 		 json
// @Produce      json
// @Param		 data body UserReg true "Данные пользователя"
// @Success      200 {object} string "Успешный ответ"
// @Failure      400 {object} ErrorResponse "Некорректный запрос"
// @Failure      401 {object} ErrorResponse "Не удалось авторизироваться"
// @Failure      404 {object} ErrorResponse "Пользователь не найден"
// @Router       /best_login [post]
func (h *Handler) HandleBestLogin(c *gin.Context) {
	var userInfo UserReg
	err := c.BindJSON(&userInfo)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error getting request data: invalid request body"})
		return
	}

	if userInfo.Username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error getting request data: empty username"})
		return
	}

	if userInfo.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error getting request data: empty password"})
		return
	}

	for _, u := range users {
		if u.Username == userInfo.Username {
			if u.Password == userInfo.Password {
				encryptedMessage, err := utils.EncryptString(u.Uuid.String(), h.publicKey)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "error getting request data: error encrypt message"})
					return
				}
				unixTime := strconv.Itoa(int(time.Now().Unix() + 5*60))
				info := u.Uuid.String() + "." + unixTime + "." + encryptedMessage
				c.SetCookie("session_token", info, 0, "", "", false, true)
				c.JSON(http.StatusOK, info)
				return
			}
			c.JSON(http.StatusUnauthorized, gin.H{"error": "error user data: incorrect password"})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "error user data: user not found"})
}

func (h *Handler) Auth(c *gin.Context) {

}

// HandleGetProfile
// @Summary      Информация о пользователя с улучщенной проверкой
// @Success      200 {object} string "Успешный ответ"
// @Failure      401 {object} ErrorResponse "Не удалось авторизироваться"
// @Failure      404 {object} ErrorResponse "Пользователь не найден"
// @Router       /profile [get]
func (h *Handler) HandleGetProfile(c *gin.Context) {
	str, err := c.Cookie("session_token")
	if err != nil {
		if err == http.ErrNoCookie {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "error parsing user data: cookies not found"})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": "error parsing user data: error getting cookie"})
		return
	}
	params := strings.Split(str, ".")
	if len(params) != 3 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "error parsing user data: invalid cookies - len params"})
		return
	}
	for _, u := range users {
		if u.Uuid.String() == params[0] {
			t, err := strconv.Atoi(params[1])
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "error parsing user data: invalid cookies - error converting data"})
				return
			}
			if t-int(time.Now().Unix()) < 0 {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "error parsing user data: invalid cookies - time out"})
				return
			}
			decryptedMessage, err := utils.DecryptString(params[2], h.privateKey)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "error getting request data: error decrypt message"})
				return
			}
			if decryptedMessage != params[0] {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "error parsing user data: invalid cookies - incorrect password"})
				return
			}
			if t-int(time.Now().Unix()) < 2*60 {
				unixTime := strconv.Itoa(int(time.Now().Unix() + 5*60))
				info := params[0] + "." + unixTime + "." + params[2]
				c.SetCookie("session_token", info, 0, "", "", false, true)
			}
			c.JSON(http.StatusOK, u)
			return
		}
	}
	c.JSON(http.StatusUnauthorized, gin.H{"error": "error parsing user data: invalid cookies - user not found"})
}

type Headers struct {
	UserAgent      string `json:"user_agent" example:"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"`
	AcceptLanguage string `json:"accept_language" example:"en-US,en;q=0.9,es;q=0.8"`
}

func (h *Handler) Middleware(c *gin.Context) {
	var header Headers
	header.UserAgent = c.GetHeader("User-Agent")
	if header.UserAgent == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error parsing user data: empty header user-agent"})
		c.Abort()
		return
	}

	header.AcceptLanguage = c.GetHeader("Accept-Language")
	if header.AcceptLanguage == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error parsing user data: empty header accept-language"})
		c.Abort()
		return
	}

	c.Set("requestHeaders", header)
	c.Next()
}

// HandleHeaders
// @Summary      Вывод заголовков
// @Success      200 {object} Headers "Успешный ответ"
// @Failure      400 {object} ErrorResponse "Некорректный запрос"
// @Router       /headers [get]
func (h *Handler) HandleHeaders(c *gin.Context) {
	head, exists := c.Get("requestHeaders")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "headers not found"})
		return
	}
	headers := head.(Headers)
	c.JSON(http.StatusOK, headers)
}

type Info struct {
	Message string  `json:"message"`
	Head    Headers `json:"header"`
}

// HandleInfo
// @Summary      Вывод заголовков с сообщением
// @Success      200 {object} Info "Успешный ответ"
// @Failure      400 {object} ErrorResponse "Некорректный запрос"
// @Router       /info [get]
func (h *Handler) HandleInfo(c *gin.Context) {
	head, exists := c.Get("requestHeaders")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "headers not found"})
		return
	}
	headers := head.(Headers)

	info := Info{
		Message: "Привет мир!",
		Head:    headers,
	}

	c.JSON(http.StatusOK, info)
}
