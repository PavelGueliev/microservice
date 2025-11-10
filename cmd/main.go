package main

import (
	echo "github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"log"
	"task4/internal/cache"
	"task4/internal/db"
	"task4/internal/handlers"
	"task4/internal/kafka"
	"task4/internal/taskService"
	"task4/internal/userService"
	"task4/internal/web/tasks"
	"task4/internal/web/users"
	"task4/pkg/redis"
)

func main() {
	database, err := db.InitDB()
	if err != nil {
		log.Fatalf("Could not connect to DB: %v", err)
	}

	rds, err := redis.New(redis.Creds("redis://secret@redis:6379/0"))
	if err != nil {
		log.Fatalf("Error to created redis: %v", err)
	}
	cacheRepository := cache.NewRepository(rds)
	cacheService := cache.New(cacheRepository)
	v := provideBrokers()
	repoTask := taskService.NewTaskRepository(database)
	taskSender, err := kafka.NewTaskSender(v)
	if err != nil {
		log.Fatalf("Error to created taskSender: %v\n", err)
	}
	serviceTask := taskService.NewTaskService(repoTask, taskSender, cacheService)

	repoUser := userService.NewUserRepository(database)
	userSender, err := kafka.NewUserSender(v)
	if err != nil {
		log.Fatalf("Error to created userSender: %v\n", err)

	}
	serviceUser := userService.NewUserService(repoUser, userSender, cacheService)

	handlerTask := handlers.NewTaskHandler(serviceTask)

	handlerUser := handlers.NewUserHandler(serviceUser)

	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	strictHandlerTask := tasks.NewStrictHandler(handlerTask, nil)
	tasks.RegisterHandlers(e, strictHandlerTask)

	strictHandlerUser := users.NewStrictHandler(handlerUser, nil)
	users.RegisterHandlers(e, strictHandlerUser)

	if err := e.Start(":8080"); err != nil {
		log.Fatalf("failed to start with err: %v", err)
	}
}

func provideBrokers() []string {
	return []string{"kafka:9092"}
}
