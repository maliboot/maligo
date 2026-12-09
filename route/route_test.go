package route

import (
	"context"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/console"

	"github.com/maliboot/maligo/route/mbast"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const controllerSrc = `package user

// #[Controller("/api/user")]
type UserController struct{}

// #[RequestMapping("create", "post")]
func (c *UserController) Create() {}

// #[RequestMapping("get", "get")]
func (c *UserController) Get() {}
`

func scan(t *testing.T, dir string) *Generator {
	t.Helper()
	mod := mbast.NewMod(dir)
	files, err := mbast.NewFiles(mod)
	if err != nil {
		t.Fatal(err)
	}
	nodes, err := files.Parser()
	if err != nil {
		t.Fatal(err)
	}
	gen := NewGenerator(nodes, "routes")
	gen.Initialize()
	return gen
}

func TestGenerator(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/demo\n\ngo 1.27\n")
	writeFile(t, filepath.Join(dir, "user", "controller.go"), controllerSrc)

	gen := scan(t, dir)

	if len(gen.Routes) != 2 {
		t.Fatalf("want 2 routes, got %d: %+v", len(gen.Routes), gen.Routes)
	}

	byHandler := map[string]RouteLine{}
	for _, r := range gen.Routes {
		byHandler[r.Handler] = r
	}
	create := byHandler["Create"]
	if create.Path != "/api/user/create" || create.Method != "POST" || create.Controller != "user.UserController" {
		t.Fatalf("Create 路由 = %+v", create)
	}
	get := byHandler["Get"]
	if get.Path != "/api/user/get" || get.Method != "GET" {
		t.Fatalf("Get 路由 = %+v", get)
	}

	out, err := gen.Render()
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		`route.Post("/api/user/create", (&user.UserController{}).Create)`,
		`route.Get("/api/user/get", (&user.UserController{}).Get)`,
		`"example.com/demo/user"`,
		`"go.laravel.com/routing"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("生成结果缺少 %q\n完整输出:\n%s", want, s)
		}
	}
}

func TestGenerateCommand(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/demo\n\ngo 1.27\n")
	writeFile(t, filepath.Join(dir, "user", "controller.go"), controllerSrc)

	g := &Generate{dir: dir, out: "routes/generated.go"}
	c := console.New(nil, io.Discard, io.Discard)

	if err := g.Run(context.Background(), c); err != nil {
		t.Fatalf("Run: %v", err)
	}
	// 已存在且未 force 时第二次运行应跳过（不报错、不覆盖）。
	if err := g.Run(context.Background(), c); err != nil {
		t.Fatalf("第二次 Run: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dir, "routes", "generated.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "route.Post") {
		t.Fatalf("生成文件内容不对:\n%s", content)
	}

	// 生成文件必须是合法 Go 语法。
	if _, err := parser.ParseFile(token.NewFileSet(), "generated.go", content, parser.ParseComments); err != nil {
		t.Fatalf("生成文件无法解析: %v\n%s", err, content)
	}
}
