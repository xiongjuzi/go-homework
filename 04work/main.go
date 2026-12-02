package main

import (
	"04work/config"
	"04work/handlers"
	"04work/middleware"
	"04work/model"
	"04work/services"
	"04work/utils"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func initmysqlData(cfg *config.Config) (*gorm.DB, error) {

	//dns := "root:123456@tcp(localhost:3307)/test?charset=utf8mb4&parseTime=True&loc=Local"
	dnsmysql := cfg.Database.Username + ":" + cfg.Database.Password + "@tcp(" + cfg.Database.Host + ":" + strconv.Itoa(cfg.Database.Port) + ")/" + cfg.Database.DBName + "?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dnsmysql), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil || db == nil {
		return nil, err
		panic("failed to connect database")
		return nil, err

	}
	return db, nil
}
func main() {
	// 加载配置
	cfg := config.Load()
	//	初始化数据库
	db, err := initmysqlData(cfg)
	if err != nil {
		panic("failed to connect database")
		return
	}
	// 自动迁移模型
	db.AutoMigrate(&model.User{}, &model.Post{}, &model.Comment{})
	// 初始化服务
	userService := services.NewUserService(db)
	postService := services.NewPostService(db)
	commentService := services.NewCommentService(db)
	userHandler := handlers.NewUserHandler(userService, []byte(cfg.JWT.Secret))
	postHandler := handlers.NewPostHandler(postService)
	commentHandler := handlers.NewCommentHandler(commentService)
	// 创建 Gin 引擎
	r := gin.Default()

	// 全局中间件
	r.Use(middleware.Logger())
	// r.Use(middleware.CORS())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		utils.Success(c, gin.H{
			"status": "ok",
		})
	})
	// 公开路由
	public := r.Group("/api/v1")
	{
		public.POST("/users/register", userHandler.Register)
		public.POST("/users/login", userHandler.Login)
	}

	// 公开路由
	protected := r.Group("/web/api")
	protected.Use(middleware.Auth([]byte(cfg.JWT.Secret)))

	{
		//文章博客
		protected.POST("/post/create", postHandler.CreatePost)
		protected.POST("/post/queryPage", postHandler.QueryPage)
		protected.GET("/post/queryById", postHandler.QueryById)
		protected.POST("/post/update", postHandler.UpdatePost)
		protected.POST("/post/delete", postHandler.DeletePost)

		//评论
		protected.POST("/comm/create", commentHandler.CreateComment)
		protected.POST("/comm/queryList", commentHandler.QueryCommentsByPostId)
	}
	addr := cfg.Server.Host + ":" + cfg.Server.Port
	r.Run(addr) // 监听并在 0.0.0.0:8080 上启动服务
}
