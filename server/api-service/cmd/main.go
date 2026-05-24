package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	"bilibili-watch-party/api-service/internal/handlers"
	"bilibili-watch-party/api-service/internal/repository"
	"bilibili-watch-party/api-service/internal/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	// 加载环境变量
	godotenv.Load()

	// 初始化数据库连接
	db, err := initDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// 初始化Redis连接
	redisClient := initRedis()
	defer redisClient.Close()

	// 初始化仓储层
	roomRepo := repository.NewRoomRepository(db)
	userRepo := repository.NewUserRepository(db)

	// 初始化服务层
	roomService := services.NewRoomService(roomRepo, userRepo, redisClient)
	bilibiliService := services.NewBilibiliService()

	// 初始化处理器
	roomHandler := handlers.NewRoomHandler(roomService)
	bilibiliHandler := handlers.NewBilibiliHandler(bilibiliService)

	// 初始化Gin路由
	router := setupRouter(roomHandler, bilibiliHandler)

	// 启动服务器
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting API service on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func initDB() (*sql.DB, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://admin:password@localhost:5432/watchparty?sslmode=disable"
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, err
	}

	// 配置连接池
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	log.Println("Database connection established")
	return db, nil
}

func initRedis() *redis.Client {
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}

	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("Failed to parse Redis URL: %v", err)
	}

	client := redis.NewClient(opt)

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	log.Println("Redis connection established")
	return client
}

func setupRouter(roomHandler *handlers.RoomHandler, bilibiliHandler *handlers.BilibiliHandler) *gin.Engine {
	router := gin.Default()

	// CORS配置
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	// API路由组
	api := router.Group("/api/v1")
	{
		// 房间管理
		rooms := api.Group("/rooms")
		{
			rooms.POST("", roomHandler.CreateRoom)
			rooms.GET("/:roomCode", roomHandler.GetRoom)
			rooms.POST("/:roomCode/join", roomHandler.JoinRoom)
			rooms.POST("/:roomCode/leave", roomHandler.LeaveRoom)
			rooms.GET("/:roomCode/members", roomHandler.GetRoomMembers)
			rooms.PUT("/:roomCode", roomHandler.UpdateRoom)
			rooms.DELETE("/:roomCode", roomHandler.CloseRoom)
		}

		// B站视频
		bilibili := api.Group("/bilibili")
		{
			bilibili.GET("/video/:bvid", bilibiliHandler.GetVideoInfo)
			bilibili.GET("/playurl/:bvid", bilibiliHandler.GetPlayURL)
		}
	}

	return router
}
