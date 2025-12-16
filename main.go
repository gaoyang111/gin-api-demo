package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// 用户结构体
type User struct {
	ID       int    `json:"id"`
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Age      int    `json:"age" binding:"gte=0,lte=130"`
}

// 产品结构体
type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

// 响应结构体
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// 全局变量（模拟数据库）
var (
	users    = make(map[int]User)
	products = []Product{
		{ID: 1, Name: "MacBook Pro", Price: 12999.99, Stock: 10},
		{ID: 2, Name: "iPhone 15", Price: 7999.99, Stock: 50},
		{ID: 3, Name: "AirPods Pro", Price: 1999.99, Stock: 100},
	}
	userIDCounter = 1
)

// 日志中间件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// 处理请求
		c.Next()

		// 记录日志
		latency := time.Since(start)
		log.Printf("[%s] %s %s %d %v",
			c.ClientIP(),
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			latency,
		)
	}
}

// 认证中间件（简单示例）
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token != "Bearer secret-token" {
			c.JSON(http.StatusUnauthorized, Response{
				Code:    401,
				Message: "未授权访问",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

func main() {
	// 设置Gin模式
	gin.SetMode(gin.DebugMode)

	// 创建路由
	router := gin.Default()

	// 使用中间件
	router.Use(Logger())

	// 健康检查接口
	router.GET("/health", healthCheck)

	// API v1 分组
	apiV1 := router.Group("/api/v1")
	{
		// 公开路由
		apiV1.GET("/products", getProducts)
		apiV1.GET("/products/:id", getProductByID)

		// 需要认证的路由
		authGroup := apiV1.Group("/admin")
		authGroup.Use(AuthMiddleware())
		{
			authGroup.POST("/users", createUser)
			authGroup.GET("/users", getAllUsers)
			authGroup.GET("/users/:id", getUserByID)
			authGroup.PUT("/users/:id", updateUser)
			authGroup.DELETE("/users/:id", deleteUser)
			authGroup.POST("/products", createProduct)
		}
	}

	// 404处理
	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, Response{
			Code:    404,
			Message: "页面未找到",
		})
	})

	// 启动服务器
	fmt.Println("🚀 服务器启动在 http://localhost:8080")
	fmt.Println("📚 可用接口:")
	fmt.Println("  GET  /health                   健康检查")
	fmt.Println("  GET  /api/v1/products          获取所有产品")
	fmt.Println("  GET  /api/v1/products/:id      获取单个产品")
	fmt.Println("  POST /api/v1/admin/users       创建用户 (需要认证)")
	fmt.Println("  GET  /api/v1/admin/users       获取所有用户 (需要认证)")
	fmt.Println("  GET  /api/v1/admin/users/:id   获取单个用户 (需要认证)")
	fmt.Println("\n🔐 测试时添加Header: Authorization: Bearer secret-token")

	if err := router.Run(":8080"); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}

// ========== 处理器函数 ==========

// 健康检查
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "服务器运行正常",
		Data: gin.H{
			"status":  "OK",
			"time":    time.Now().Format("2006-01-02 15:04:05"),
			"version": "1.0.0",
		},
	})
}

// 获取所有产品
func getProducts(c *gin.Context) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "成功",
		Data:    products,
	})
}

// 获取单个产品
func getProductByID(c *gin.Context) {
	id := c.Param("id")

	// 这里简单演示，实际应该从数据库查询
	for _, product := range products {
		if fmt.Sprintf("%d", product.ID) == id {
			c.JSON(http.StatusOK, Response{
				Code:    200,
				Message: "成功",
				Data:    product,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, Response{
		Code:    404,
		Message: "产品未找到",
	})
}

// 创建用户
func createUser(c *gin.Context) {
	var newUser User

	// 绑定JSON数据
	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "参数错误: " + err.Error(),
		})
		return
	}

	// 分配ID
	newUser.ID = userIDCounter
	users[userIDCounter] = newUser
	userIDCounter++

	c.JSON(http.StatusCreated, Response{
		Code:    201,
		Message: "用户创建成功",
		Data:    newUser,
	})
}

// 获取所有用户
func getAllUsers(c *gin.Context) {
	// 转换为切片
	userList := make([]User, 0, len(users))
	for _, user := range users {
		userList = append(userList, user)
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "成功",
		Data:    userList,
	})
}

// 获取单个用户
func getUserByID(c *gin.Context) {
	id := c.Param("id")
	var userID int
	if _, err := fmt.Sscanf(id, "%d", &userID); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "ID格式错误",
		})
		return
	}

	if user, exists := users[userID]; exists {
		c.JSON(http.StatusOK, Response{
			Code:    200,
			Message: "成功",
			Data:    user,
		})
	} else {
		c.JSON(http.StatusNotFound, Response{
			Code:    404,
			Message: "用户未找到",
		})
	}
}

// 更新用户
func updateUser(c *gin.Context) {
	id := c.Param("id")
	var userID int
	if _, err := fmt.Sscanf(id, "%d", &userID); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "ID格式错误",
		})
		return
	}

	// 检查用户是否存在
	if _, exists := users[userID]; !exists {
		c.JSON(http.StatusNotFound, Response{
			Code:    404,
			Message: "用户未找到",
		})
		return
	}

	var updateData User
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "参数错误: " + err.Error(),
		})
		return
	}

	updateData.ID = userID
	users[userID] = updateData

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "用户更新成功",
		Data:    updateData,
	})
}

// 删除用户
func deleteUser(c *gin.Context) {
	id := c.Param("id")
	var userID int
	if _, err := fmt.Sscanf(id, "%d", &userID); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "ID格式错误",
		})
		return
	}

	if _, exists := users[userID]; exists {
		delete(users, userID)
		c.JSON(http.StatusOK, Response{
			Code:    200,
			Message: "用户删除成功",
		})
	} else {
		c.JSON(http.StatusNotFound, Response{
			Code:    404,
			Message: "用户未找到",
		})
	}
}

// 创建产品
func createProduct(c *gin.Context) {
	var newProduct Product
	if err := c.ShouldBindJSON(&newProduct); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "参数错误: " + err.Error(),
		})
		return
	}

	// 分配ID
	newProduct.ID = len(products) + 1
	products = append(products, newProduct)

	c.JSON(http.StatusCreated, Response{
		Code:    201,
		Message: "产品创建成功",
		Data:    newProduct,
	})
}
