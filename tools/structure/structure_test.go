package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const appDir = "testdata/app"

var update = flag.Bool("update", false, "testdata/app.golden.md を書き直す")

func TestGenerate_Golden(t *testing.T) {
	got, err := generate(appDir, nil)
	require.NoError(t, err)

	golden := "testdata/app.golden.md"
	if *update {
		require.NoError(t, os.WriteFile(golden, []byte(got), 0o644))
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	assert.Equal(t, string(want), got)
}

func TestGenerate_Deterministic(t *testing.T) {
	first, err := generate(appDir, nil)
	require.NoError(t, err)
	second, err := generate(appDir, nil)
	require.NoError(t, err)
	assert.Equal(t, first, second)
}

type edit struct {
	file, old, new string
}

// 元のコードを1か所ずつ変え、その変更が出力に現れることを確かめる
func TestGenerate_Changes(t *testing.T) {
	const (
		repoFile    = "internal/infra/mysql/todo_repository.go"
		usecaseFile = "internal/usecase/todo_usecase.go"
		handlerFile = "internal/adapter/handler/todo_handler.go"
		routerFile  = "internal/adapter/router/router.go"
		mainFile    = "cmd/api/main.go"
		domainFile  = "internal/domain/todo.go"
		appPkg      = "my-todo/tools/structure/testdata/app"
	)
	tests := []struct {
		name  string
		edits []edit
		want  string
	}{
		{
			name: "実装に書き込みを足すと、DB操作に出る",
			edits: []edit{{repoFile,
				"	todo := toDomainTodo(t)\n	return &todo, nil",
				"	_ = r.client.Todo.DeleteOneID(id).Exec(ctx)\n	todo := toDomainTodo(t)\n	return &todo, nil"}},
			want: "| GET /todos/:id | handler.TodoHandler.Get | usecase.GetTodo | domain.TodoFinder | todos: SELECT, DELETE |",
		},
		{
			name: "usecase に能力を足すと、能力の列に出る",
			edits: []edit{
				{usecaseFile,
					"type GetTodo struct {\n	finder domain.TodoFinder\n}\n\nfunc NewGetTodo(finder domain.TodoFinder) *GetTodo {\n	return &GetTodo{finder: finder}",
					"type GetTodo struct {\n	finder  domain.TodoFinder\n	deleter domain.TodoDeleter\n}\n\nfunc NewGetTodo(finder domain.TodoFinder, deleter domain.TodoDeleter) *GetTodo {\n	return &GetTodo{finder: finder, deleter: deleter}"},
				{mainFile, "usecase.NewGetTodo(repo)", "usecase.NewGetTodo(repo, repo)"},
			},
			want: "| GET /todos/:id | handler.TodoHandler.Get | usecase.GetTodo | domain.TodoFinder, domain.TodoDeleter | todos: SELECT; todos: DELETE |",
		},
		{
			name:  "Limit のない一覧の取得は LIMITなし と出る",
			edits: []edit{{repoFile, "query.Limit(limit).All(ctx)", "query.All(ctx)"}},
			want:  "todos: COUNT, SELECT (LIMITなし)",
		},
		{
			name:  "分類できない ent の呼び出しは解析不能に出る",
			edits: []edit{{repoFile, "	return r.client.Todo.DeleteOneID(id).Exec(ctx)", "	_ = r.client.Debug()\n	return r.client.Todo.DeleteOneID(id).Exec(ctx)"}},
			want:  "- mysql.TodoRepository.Delete: 分類できない ent の呼び出し Client.Debug",
		},
		{
			name:  "パスが文字列リテラルでないルートは解析不能に出る",
			edits: []edit{{routerFile, "	router.GET(\"/todos/:id\", todoHandler.Get)", "	path := \"/todos/:id\"\n	router.GET(path, todoHandler.Get)"}},
			want:  "- router.SetupRouter: GET のルートのパスが文字列リテラルでない",
		},
		{
			name:  "usecase のフィールドを辿れない呼び出しは解析不能に出る",
			edits: []edit{{handlerFile, "	todo, err := h.usecases.Get.Execute(", "	uc := h.usecases.Get\n	todo, err := uc.Execute("}},
			want:  "- handler.TodoHandler.Get: usecase のフィールドを辿れない Execute の呼び出し",
		},
		{
			name:  "コンストラクタの呼び出しでない値は解析不能に出る",
			edits: []edit{{mainFile, "		Get:    usecase.NewGetTodo(repo),", "		Get:    getTodo,"}, {mainFile, "	repo := mysql.NewTodoRepository(client)", "	repo := mysql.NewTodoRepository(client)\n	getTodo := usecase.NewGetTodo(repo)"}},
			want:  "- main.main: Get に入る値がコンストラクタの呼び出しでない",
		},
		{
			name: "能力に interface のまま渡すと解析不能に出る",
			edits: []edit{
				{mainFile, "\"" + appPkg + "/internal/infra/mysql\"", "\"" + appPkg + "/internal/domain\"\n	\"" + appPkg + "/internal/infra/mysql\""},
				{mainFile, "	repo := mysql.NewTodoRepository(client)", "	repo := mysql.NewTodoRepository(client)\n	var finder domain.TodoFinder = repo"},
				{mainFile, "usecase.NewGetTodo(repo)", "usecase.NewGetTodo(finder)"},
			},
			want: "- usecase.GetTodo: domain.TodoFinder に渡す値が具体的な型でない",
		},
		{
			name:  "handler がメソッドでないルートは解析不能に出る",
			edits: []edit{{routerFile, "	router.DELETE(\"/todos/:id\", todoHandler.Delete)", "	router.DELETE(\"/todos/:id\", todoHandler.Delete)\n	router.GET(\"/metrics\", gin.Logger())"}},
			want:  "- router.SetupRouter: GET /metrics の handler がメソッドでない",
		},
		{
			name: "usecase の Execute 以外の呼び出しは解析不能に出る",
			edits: []edit{
				{handlerFile, "type GetTodoUsecase interface {\n", "type GetTodoUsecase interface {\n	Validate(id string) error\n"},
				{handlerFile, "	todo, err := h.usecases.Get.Execute(", "	_ = h.usecases.Get.Validate(c.Param(\"id\"))\n	todo, err := h.usecases.Get.Execute("},
				{usecaseFile, "func (u *GetTodo) Execute(", "func (u *GetTodo) Validate(id string) error { return nil }\n\nfunc (u *GetTodo) Execute("},
			},
			want: "- handler.TodoHandler.Get: usecase の Execute 以外のメソッド Validate の呼び出し",
		},
		{
			name: "domain の interface でないフィールドは能力に出ない",
			edits: []edit{
				{usecaseFile, "import (\n	\"context\"\n", "import (\n	\"context\"\n	\"io\"\n"},
				{usecaseFile, "type GetTodo struct {\n	finder domain.TodoFinder\n}", "type GetTodo struct {\n	finder domain.TodoFinder\n	out    io.Writer\n}"},
			},
			want: "| GET /todos/:id | handler.TodoHandler.Get | usecase.GetTodo | domain.TodoFinder | todos: SELECT |",
		},
		{
			name:  "別の文で付けた Limit は LIMITなし と出る",
			edits: []edit{{repoFile, "	todos, err := query.Limit(limit).All(ctx)", "	query = query.Limit(limit)\n	todos, err := query.All(ctx)"}},
			want:  "todos: COUNT, SELECT (LIMITなし)",
		},
		{
			name:  "goroutine の起動が出る",
			edits: []edit{{usecaseFile, "	return u.deleter.Delete(ctx, id)", "	go func() {}()\n	return u.deleter.Delete(ctx, id)"}},
			want:  "## goroutine の起動\n\n- usecase.DeleteTodo.Execute\n",
		},
		{
			name: "DB 以外の外部I/Oが出る",
			edits: []edit{
				{usecaseFile, "import (\n	\"context\"\n", "import (\n	\"context\"\n	\"net/http\"\n"},
				{usecaseFile, "	return u.deleter.Delete(ctx, id)", "	_, _ = http.Get(\"http://example.com\")\n	return u.deleter.Delete(ctx, id)"},
			},
			want: "- usecase.DeleteTodo.Execute: net/http.Get",
		},
		{
			name: "os/exec の使用が外部I/Oに出る",
			edits: []edit{
				{usecaseFile, "import (\n	\"context\"\n", "import (\n	\"context\"\n	\"os/exec\"\n"},
				{usecaseFile, "	return u.deleter.Delete(ctx, id)", "	_ = exec.Command(\"true\")\n	return u.deleter.Delete(ctx, id)"},
			},
			want: "- usecase.DeleteTodo.Execute: os/exec.Command",
		},
		{
			name: "ファイル操作が外部I/Oに出る",
			edits: []edit{
				{usecaseFile, "import (\n	\"context\"\n", "import (\n	\"context\"\n	\"os\"\n"},
				{usecaseFile, "	return u.deleter.Delete(ctx, id)", "	_, _ = os.ReadFile(\"todo.txt\")\n	return u.deleter.Delete(ctx, id)"},
			},
			want: "- usecase.DeleteTodo.Execute: os.ReadFile",
		},
		{
			name: "reflect の使用が出る",
			edits: []edit{
				{domainFile, "import (\n	\"context\"\n	\"errors\"\n", "import (\n	\"context\"\n	\"errors\"\n	\"reflect\"\n"},
				{domainFile, "	t.Title = title\n", "	t.Title = title\n	_ = reflect.TypeOf(t)\n"},
			},
			want: "## reflect の使用\n\n- internal/domain\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := generate(appDir, overlayOf(t, tt.edits))
			require.NoError(t, err)
			assert.Contains(t, got, tt.want)
		})
	}
}

func overlayOf(t *testing.T, edits []edit) map[string][]byte {
	t.Helper()
	contents := map[string]string{}
	for _, e := range edits {
		path, err := filepath.Abs(filepath.Join(appDir, e.file))
		require.NoError(t, err)
		src, ok := contents[path]
		if !ok {
			b, err := os.ReadFile(path)
			require.NoError(t, err)
			src = string(b)
		}
		require.Contains(t, src, e.old, "%s に置き換える元のコードがない", e.file)
		contents[path] = strings.Replace(src, e.old, e.new, 1)
	}
	overlay := map[string][]byte{}
	for path, src := range contents {
		overlay[path] = []byte(src)
	}
	return overlay
}
