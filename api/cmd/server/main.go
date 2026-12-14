package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/go-sql-driver/mysql"
	"github.com/kakozane/kakozane-blog/api/internal/config"
	"github.com/kakozane/kakozane-blog/api/internal/handler"
	"github.com/kakozane/kakozane-blog/api/internal/repository"
	"github.com/kakozane/kakozane-blog/api/internal/router"
	"github.com/kakozane/kakozane-blog/api/internal/service"
	"github.com/kakozane/kakozane-blog/api/migrations"
	"github.com/redis/go-redis/v9"
)

//go:generate go tool swag init -g main.go -d .,../../internal/handler,../../internal/model --parseInternal -o ../../docs

// @title Kakozane Blog API
// @version 1.0
// @description 博客 API。登录使用同源 HTTPS HttpOnly Cookie，前台和后台会话独立。先调用对应登录接口，再使用 Try it out；不使用 Bearer Token。当前文档覆盖健康检查、登录会话、文章及写作工作流。
// @BasePath /api/v1
// @schemes https
func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	fmt.Println("OSS Go SDK Version: ", oss.Version())
	path := os.Getenv("BLOG_CONFIG_PATH")
	if path == "" {
		path = "config.yaml"
	}
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}

	mySQLConfig := mysql.NewConfig()
	mySQLConfig.User = cfg.MySQL.User
	mySQLConfig.Passwd = cfg.MySQL.Password
	mySQLConfig.Net = "tcp"
	mySQLConfig.Addr = net.JoinHostPort(cfg.MySQL.Host, strconv.Itoa(cfg.MySQL.Port))
	mySQLConfig.DBName = cfg.MySQL.Database
	mySQLConfig.ParseTime = true
	mySQLConfig.ClientFoundRows = true
	mySQLConfig.Timeout = 5 * time.Second
	mySQLConfig.ReadTimeout = 10 * time.Second
	mySQLConfig.WriteTimeout = 10 * time.Second
	db, err := sql.Open("mysql", mySQLConfig.FormatDSN())
	if err != nil {
		return fmt.Errorf("open mysql: %w", err)
	}
	defer db.Close()
	// 与其他项目共享最多 50 个数据库连接，为其他服务和运维保留余量。
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxIdleTime(time.Minute)
	db.SetConnMaxLifetime(5 * time.Minute)

	redisClient := redis.NewClient(&redis.Options{Addr: cfg.Redis.Address, Password: cfg.Redis.Password, ContextTimeoutEnabled: true})
	defer redisClient.Close()

	passwordTransport, err := handler.NewPasswordTransport(redisClient)
	if err != nil {
		return fmt.Errorf("initialize password encryption: %w", err)
	}

	// 在入口处组装依赖，业务层不负责创建数据库连接。
	healthService := service.NewHealthService(repository.NewHealthRepository(db, redisClient))
	authService := service.NewAuthService(repository.NewAuthRepository(db, redisClient))
	contentRepo := repository.NewContentRepository(db)
	eventService := service.NewEventService(repository.NewEventRepository(redisClient))
	contentService := service.NewContentService(contentRepo, eventService)
	userRepo := repository.NewUserRepository(db, redisClient)
	roleRepo := repository.NewRoleRepository(db)
	userService := service.NewUserService(userRepo, roleRepo, service.NewRegistrationEmail(redisClient, cfg.Mail.ResendAPIKey, cfg.Mail.From))
	roleService := service.NewRoleService(roleRepo)
	commentService := service.NewCommentService(repository.NewCommentRepository(db, redisClient), contentRepo, repository.NewAuthRepository(db, redisClient))
	likeService := service.NewLikeService(repository.NewLikeRepository(db), contentRepo)
	friendService := service.NewFriendService(repository.NewFriendRepository(db))
	projectService := service.NewProjectService(repository.NewProjectRepository(db))
	pageRepo := repository.NewPageRepository(db)
	pageService := service.NewPageService(pageRepo)
	sayService := service.NewSayService(repository.NewSayRepository(db))
	mediaRepo, err := repository.NewMediaRepository(db, cfg.Media.Directory)
	if err != nil {
		return fmt.Errorf("create media directory: %w", err)
	}
	mediaService := service.NewMediaService(mediaRepo)
	visitorCardRepo, err := repository.NewVisitorCardRepository(db, redisClient, cfg.Media.Directory)
	if err != nil {
		return fmt.Errorf("create visitor card directory: %w", err)
	}
	visitorCardService := service.NewVisitorCardService(visitorCardRepo, userRepo, cfg.Renderer.URL)
	userService.SetVisitorCardService(visitorCardService)
	siteRepo := repository.NewSiteRepository(db)
	siteService := service.NewSiteService(siteRepo, eventService)
	feedService := service.NewFeedService(contentRepo, siteRepo, pageRepo)
	startupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := healthService.Check(startupCtx); err != nil {
		return fmt.Errorf("check dependencies: %w", err)
	}
	if err := migrations.Apply(startupCtx, db); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	monitorService := service.NewMonitorService(repository.NewMonitorRepository(db, redisClient, mySQLConfig.Addr, cfg.MySQL.Database), cfg.Media.Directory)
	monitorCtx, stopMonitor := context.WithCancel(context.Background())
	monitorDone := make(chan struct{})
	go func() { defer close(monitorDone); monitorService.Run(monitorCtx) }()
	visitorCardDone := visitorCardService.StartWorkers(monitorCtx, 2)
	defer func() { stopMonitor(); <-monitorDone; <-visitorCardDone }()

	server := &http.Server{
		Addr:              net.JoinHostPort("", strconv.Itoa(cfg.Server.Port)),
		Handler:           router.New(cfg.Server.SwaggerEnabled, handler.NewHealthHandler(healthService), handler.NewAuthHandler(authService, cfg.Auth.SSOSites), handler.NewContentHandler(contentService), handler.NewUserHandler(userService), handler.NewRoleHandler(roleService), handler.NewVisitorCardHandler(visitorCardService), handler.NewCommentHandler(commentService), handler.NewLikeHandler(likeService, authService), handler.NewEventHandler(eventService), handler.NewFriendHandler(friendService), handler.NewProjectHandler(projectService), handler.NewPageHandler(pageService), handler.NewSayHandler(sayService), handler.NewMediaHandler(mediaService), handler.NewSiteHandler(siteService), handler.NewFeedHandler(feedService, sayService), passwordTransport, handler.NewMonitorHandler(monitorService)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-shutdownCtx.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			slog.Error("shutdown server", "error", err)
			_ = server.Close()
		}
	}()
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	<-shutdownDone
	return nil
}
