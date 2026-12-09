// Package route 提供 maligo 的注解路由生成器（maligo:route:generate 命令），
// 从 easycli 移植：复用 mbast 扫描器解析 #[Controller]/#[RequestMapping] 注解，
// 模板输出改为生成 Laravel Go 的 routing.Router 注册（route.Get/route.Post）。
package route

import (
	"context"
	"flag"
	"os"
	"path/filepath"

	"go.laravel.com/console"

	"github.com/maliboot/maligo/route/mbast"
	"github.com/maliboot/maligo/route/mbast/attribute"
)

// RouteLine 一条生成的路由注册。
type RouteLine struct {
	Method     string // GET / POST（OpenEBot 只允许这两种）
	Path       string
	Controller string // 控制器引用，如 "user.UserController"
	Handler    string // 处理方法名
}

// Generator 路由生成器：扫描节点 -> 路由行 -> 渲染模板。
type Generator struct {
	Package string
	Imports map[string]string // 包全限定名 -> 别名（空别名表示用包自带名）
	Routes  []RouteLine

	nodes mbast.Nodes
}

// NewGenerator 构造生成器。pkg 为生成文件的包名。
func NewGenerator(nodes mbast.Nodes, pkg string) *Generator {
	return &Generator{nodes: nodes, Package: pkg, Imports: map[string]string{}}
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
				path := a.GetPathByPrefix(ctrl.Prefix)

				for _, method := range a.Methods {
					if method != "GET" && method != "POST" {
						// OpenEBot 约定：只有 GET 和 POST。
						continue
					}
					g.Routes = append(g.Routes, RouteLine{
						Method:     method,
						Path:       path,
						Controller: ref,
						Handler:    node.Name,
					})
				}
			}
		}
	}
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

	gen := NewGenerator(nodes, packageOf(g.out))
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
