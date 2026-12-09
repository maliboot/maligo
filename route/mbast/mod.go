// Package mbast 是 maligo 的注解路由扫描器，从 easycli 的 mbast 移植：
// 用 go/ast 扫描 #[Controller] / #[RequestMapping] 注释，产出可生成路由
// 注册代码的节点树。依赖由 x/tools inspector 改为标准库 go/ast，由 samber/lo
// 改为标准库实现。
package mbast

import (
	"bufio"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// Mod 描述被扫描的 Go 模块。
type Mod interface {
	GetPkgFQN(filePath string) string
	GetName() string
	GetPath() string
}

// NewMod 从 modPath（含 go.mod 的目录）构造模块描述。
func NewMod(modPath string) Mod {
	ins := &mod{}

	absPath, err := filepath.Abs(modPath)
	if err != nil {
		log.Fatal(err)
	}

	ins.path = absPath
	ins.initialize()
	return ins
}

type mod struct {
	name string
	path string
}

func (m *mod) initialize() {
	modFilePath := filepath.Join(m.path, "go.mod")
	f, err := os.Open(modFilePath)
	if err == nil {
		scanner := bufio.NewScanner(f)
		if scanner.Scan() {
			m.name = strings.TrimPrefix(scanner.Text(), "module ")
		}
	} else {
		panic(err)
	}
	_ = f.Close()
}

func (m *mod) GetName() string { return m.name }

func (m *mod) GetPath() string { return m.path }

// GetPkgFQN 把文件绝对路径换算成包的全限定名（module/path/to/pkg）。
func (m *mod) GetPkgFQN(filePath string) string {
	result := strings.Replace(filePath, m.path, m.name, 1)
	resultSlice := strings.Split(result, string(os.PathSeparator))
	if strings.Contains(resultSlice[len(resultSlice)-1], ".go") {
		resultSlice = resultSlice[:len(resultSlice)-1]
	}

	return strings.Join(resultSlice, "/")
}
