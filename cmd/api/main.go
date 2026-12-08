package main

import (
	"log"
	"os"

	"my-todo/internal/adapter/handler"
	"my-todo/internal/adapter/router"
	"my-todo/internal/infra/mysql"
	"my-todo/internal/usecase"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found")
	}

	dsn := os.Getenv("DATABASE_URL")
	client, err := mysql.NewClient(dsn)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer func() { _ = client.Close() }()

	repo := mysql.NewTodoRepository(client)
	h := handler.NewTodoHandler(handler.TodoUsecases{
		Create: usecase.NewCreateTodo(repo),
		List:   usecase.NewListTodos(repo),
		Get:    usecase.NewGetTodo(repo),
		Update: usecase.NewUpdateTodo(repo, repo),
		Delete: usecase.NewDeleteTodo(repo),
	})

	r := router.SetupRouter(h)
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
