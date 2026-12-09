// Package route 提供 maligo 的注解路由生成器（maligo:route:generate 命令），
// 从 easycli 移植：复用 mbast 扫描器解析 #[Controller]/#[RequestMapping] 注解，
// 模板输出改为生成 Laravel Go 的 routing.Router 注册（route.Get/route.Post），
// 并支持 auth/middlewares 参数挂中间件。
package route

import (
	"context"
	"flag"
	"os"
	"path"
	"path/filepath"
	"strings"

	"go.laravel.com/console"

	"github.com/maliboot/maligo/route/mbast"
	"github.com/maliboot/maligo/route/mbast/attribute"
)

// RouteLine 一条生成的路由注册。
type RouteLine struct {
	Method      string // GET / POST（OpenEBot 只允许这两种）
	Path        string
	Controller  string   // 控制器引用，如 "user.UserController"
	Handler     string   // 处理方法名
	Middlewares []string // 已解析的中间件调用表达式，如 "http.Auth()"
}

// Generator 路由生成器：扫描节点 -> 路由行 -> 渲染模板。
type Generator struct {
	Package string
	Module  string            // 被扫描模块名（go.mod 的 module），用于拼中间件导入路径
	Imports map[string]string // 包全限定名 -> 别名（空别名表示用包自带名）
	Routes  []RouteLine

	nodes mbast.Nodes
}

// NewGenerator 构造生成器。pkg 为生成文件的包名，module 为被扫描模块名。
func NewGenerator(nodes mbast.Nodes, pkg, module string) *Generator {
	return &Generator{nodes: nodes, Package: pkg, Module: module, Imports: map[string]string{}}
}

// Initialize 从扫描节点中提取路由与导入。
func (g *Generator) Initialize() {
	g.nodes = g.nodes.FillNodesAlias()

	for _, node := range g.nodes {
		if len(node.Attributes) == 0 {
			continue
		}

		for _, attr := range node.Attributes {
			switch a := attr.(type) {
			case *attribute.Controller:
				g.Imports[node.PackageFQN] = node.PackageAlias

			case *attribute.RequestMapping:
				if node.Receiver == nil {
					continue
				}

				var ctrl *attribute.Controller
				for _, ra := range node.Receiver.Attributes {
					if rc, ok := ra.(*attribute.Controller); ok {
						ctrl = rc
					}
				}
				if ctrl == nil {
					continue
				}

				g.Imports[node.PackageFQN] = node.PackageAlias
				ref := node.Receiver.GetTplRef()
				p := a.GetPathByPrefix(ctrl.Prefix)
				middlewares := g.middlewaresFor(a, ctrl)

				for _, method := range a.Methods {
					if method != "GET" && method != "POST" {
						// OpenEBot 约定：只有 GET 和 POST。
						continue
					}
					g.Routes = append(g.Routes, RouteLine{
						Method:      method,
						Path:        p,
						Controller:  ref,
						Handler:     node.Name,
						Middlewares: middlewares,
					})
				}
			}
		}
	}
}

// middlewaresFor 合并控制器与方法的 auth/middlewares 注解，解析成中间件调用
// 表达式。顺序：auth 最外层，其次控制器级中间件，最后方法级中间件。
func (g *Generator) middlewaresFor(a *attribute.RequestMapping, ctrl *attribute.Controller) []string {
	refs := make([]string, 0)
	seen := make(map[string]bool)

	add := func(ref string) {
		ref = strings.TrimSpace(ref)
		if ref == "" || seen[ref] {
			return
		}
		if r := g.resolveMiddleware(ref); r != "" {
			seen[ref] = true
			refs = append(refs, r)
		}
	}

	auth := a.Auth
	if auth == "" {
		auth = ctrl.Auth
	}
	add(auth)

	for _, m := range ctrl.Middlewares {
		add(m)
	}
	for _, m := range a.Middlewares {
		add(m)
	}

	return refs
}

// resolveMiddleware 把 "user/adapter/http.Auth" 形式的中间件引用解析为
// "<alias>.<Name>()" 调用表达式，并登记对应导入。约定被引用符号是一个无参
// 构造函数，返回 web.Middleware。
func (g *Generator) resolveMiddleware(ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}

	i := strings.LastIndex(ref, ".")
	if i <= 0 || i == len(ref)-1 {
		return ""
	}
	pkgPath, name := ref[:i], ref[i+1:]
	if pkgPath == "" || name == "" {
		return ""
	}

	fqn := pkgPath
	if g.Module != "" {
		fqn = g.Module + "/" + pkgPath
	}
	if existing, ok := g.Imports[fqn]; ok {
		if existing != "" {
			return existing + "." + name + "()"
		}
		// 空别名表示按包自带名引用，用路径末段作为包名。
		return path.Base(pkgPath) + "." + name + "()"
	}

	alias := path.Base(pkgPath)
	if usedAlias(g.Imports, alias) {
		alias += "2"
	}
	g.Imports[fqn] = alias
	return alias + "." + name + "()"
}

// usedAlias 判断 Imports 里是否已占用某个别名。
func usedAlias(imports map[string]string, alias string) bool {
	for _, a := range imports {
		if a == alias {
			return true
		}
	}
	return false
}

// Generate 注解路由生成命令，实现 laravel.Command（Name/Description/Run）。
// 注册到 laravel.Options.Commands 即可使用。
type Generate struct {
	dir   string
	out   string
	force bool
}

// Name 返回命令名。
func (g *Generate) Name() string { return "maligo:route:generate" }

// Description 返回命令简介。
func (g *Generate) Description() string {
	return "扫描 #[Controller]/#[RequestMapping] 注解并生成 Laravel Go 路由注册"
}

// Flags 声明命令参数。
func (g *Generate) Flags(flags *flag.FlagSet) {
	flags.StringVar(&g.dir, "dir", ".", "要扫描的模块目录（含 go.mod）")
	flags.StringVar(&g.out, "out", "routes/generated.go", "生成文件的路径（相对模块目录）")
	flags.BoolVar(&g.force, "force", false, "目标文件已存在时强制覆盖")
}

// Run 执行命令。
func (g *Generate) Run(_ context.Context, c *console.Console) error {
	mod := mbast.NewMod(g.dir)
	files, err := mbast.NewFiles(mod)
	if err != nil {
		return err
	}
	nodes, err := files.Parser()
	if err != nil {
		return err
	}

	gen := NewGenerator(nodes, packageOf(g.out), mod.GetName())
	gen.Initialize()
	content, err := gen.Render()
	if err != nil {
		return err
	}

	target := filepath.Join(mod.GetPath(), g.out)
	if err := writeGenerated(target, content, g.force); err != nil {
		return err
	}

	if len(gen.Routes) == 0 {
		c.Warnf("未发现任何 #[Controller]/#[RequestMapping] 注解路由")
	} else {
		c.Successf("生成 %d 条路由 -> %s", len(gen.Routes), g.out)
	}
	return nil
}

// packageOf 从输出文件路径推断包名。
func packageOf(out string) string {
	pkg := filepath.Base(filepath.Dir(out))
	if pkg == "." || pkg == "/" || pkg == "" {
		return "routes"
	}
	return pkg
}

// writeGenerated 写出生成文件；已存在且未 force 时跳过。
func writeGenerated(path string, content []byte, force bool) error {
	if _, err := os.Stat(path); err == nil && !force {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o644)
}
