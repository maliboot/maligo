package mbast

import (
	"go/ast"
	"go/token"
)

// File 一个被解析的 Go 源文件。
type File struct {
	path string
	mod  Mod
	ast  *ast.File
}

// getPkgName 返回文件的包名（取自 package 声明，比目录名更可靠）。
func (f *File) getPkgName() string {
	if f.ast.Name == nil {
		return ""
	}
	return f.ast.Name.Name
}

// parser 扫描文件里的类型与函数节点。用标准库 go/ast 做前序遍历，语义对齐
// easycli 基于 x/tools inspector 的实现：先访问 GenDecl 再访问其 TypeSpec 子节点。
func (f *File) parser() ([]*Node, error) {
	pkgName := f.getPkgName()
	pkgFQN := f.mod.GetPkgFQN(f.path)

	var nodes = make([]*Node, 0)
	var parentDoc string
	ast.Inspect(f.ast, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GenDecl:
			if x.Tok != token.TYPE {
				return false
			}
			// 只有非括号形式（单条 type 声明）的注释挂在 GenDecl 上，
			// 需要透传给唯一的 TypeSpec 子节点。
			if !x.Lparen.IsValid() {
				if x.Doc == nil {
					return false
				}
				parentDoc = x.Doc.Text()
			}
			return true
		case *ast.TypeSpec:
			var doc Doc
			if x.Doc == nil {
				doc = Doc(parentDoc)
				parentDoc = ""
			} else {
				doc = Doc(x.Doc.Text())
			}

			nodes = append(nodes, &Node{
				Name:         x.Name.Name,
				PackageName:  pkgName,
				PackageAlias: "",
				PackageFQN:   pkgFQN,
				Type:         TypeFromExpr(x.Type),
				Attributes:   doc.ParseAttributes(),
			})
			return false
		case *ast.FuncDecl:
			if x.Doc == nil {
				return false
			}

			doc := Doc(x.Doc.Text())
			var attached *Node
			if x.Recv != nil {
				for _, l := range x.Recv.List {
					star, ok := l.Type.(*ast.StarExpr)
					if !ok {
						continue
					}
					idt, ok := star.X.(*ast.Ident)
					if !ok {
						continue
					}
					for i := 0; i < len(nodes); i++ {
						if nodes[i].Type == StructType && nodes[i].Name == idt.Name {
							attached = nodes[i]
						}
					}
				}
			}
			nodes = append(nodes, &Node{
				Name:         x.Name.Name,
				PackageName:  pkgName,
				PackageAlias: "",
				PackageFQN:   pkgFQN,
				Type:         TypeFromExpr(x.Type),
				Receiver:     attached,
				Attributes:   doc.ParseAttributes(),
			})
			return false
		}
		return true
	})
	return nodes, nil
}
