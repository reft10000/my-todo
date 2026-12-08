# 構造のスナップショット

`make structure` で生成する。手で編集しない。PR ではこのファイルの差分を確認する。

## エンドポイント

| エンドポイント | handler | usecase | 能力 | DB操作 |
|---|---|---|---|---|
| GET /health | (無名関数) | - | - | - |
| GET /todos | handler.TodoHandler.List | usecase.ListTodos | domain.TodoLister | todos: COUNT, SELECT (LIMITあり) |
| POST /todos | handler.TodoHandler.Create | usecase.CreateTodo | domain.TodoCreator | todos: INSERT |
| GET /todos/:id | handler.TodoHandler.Get | usecase.GetTodo | domain.TodoFinder | todos: SELECT |
| PATCH /todos/:id | handler.TodoHandler.Update | usecase.UpdateTodo | domain.TodoUpdater | todos: TX { SELECT FOR UPDATE, UPDATE } |
| DELETE /todos/:id | handler.TodoHandler.Delete | usecase.DeleteTodo | domain.TodoDeleter | todos: DELETE |

## 能力の実装

| 能力 | 実装 | DB操作 |
|---|---|---|
| domain.TodoCreator.Create | mysql.TodoRepository.Create | todos: INSERT |
| domain.TodoDeleter.Delete | mysql.TodoRepository.Delete | todos: DELETE |
| domain.TodoFinder.FindByID | mysql.TodoRepository.FindByID | todos: SELECT |
| domain.TodoLister.List | mysql.TodoRepository.List | todos: COUNT, SELECT (LIMITあり) |
| domain.TodoUpdater.Update | mysql.TodoRepository.Update | todos: TX { SELECT FOR UPDATE, UPDATE } |

## 起動時の副作用

- main.main: DB接続 (ent.Open), DDL (Schema.Create)

## goroutine の起動

- なし

## DB 以外の外部I/O

- なし

## reflect の使用

- なし

## 解析不能

- なし
