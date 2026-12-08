package main

import (
	"log"

	"my-todo/tools/structure/testdata/app/internal/adapter/handler"
	"my-todo/tools/structure/testdata/app/internal/adapter/router"
	"my-todo/tools/structure/testdata/app/internal/infra/mysql"
	"my-todo/tools/structure/testdata/app/internal/usecase"
)

func main() {
	client, err := mysql.NewClient("dsn")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close() }()

	repo := mysql.NewTodoRepository(client)
	h := handler.NewTodoHandler(handler.TodoUsecases{
		Create: usecase.NewCreateTodo(repo),
		List:   usecase.NewListTodos(repo),
		Get:    usecase.NewGetTodo(repo),
		Update: usecase.NewUpdateTodo(repo),
		Delete: usecase.NewDeleteTodo(repo),
	})
	if err := router.SetupRouter(h).Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
