package mbast

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
)

// Files 文件集合。
type Files []*File

// NewFiles 遍历模块目录，解析所有 .go 文件。
func NewFiles(modIns Mod) (Files, error) {
	var result = make([]*File, 0)
	err := filepath.Walk(modIns.GetPath(), func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			fmt.Printf("prevent panic by handling failure accessing a path %q: %v\n", path, err)
			return err
		}

		if info.IsDir() || !strings.HasSuffix(info.Name(), ".go") {
			return nil
		}

		fSet := token.NewFileSet()
		fAst, err := parser.ParseFile(fSet, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}

		result = append(result, &File{
			path: path,
			mod:  modIns,
			ast:  fAst,
		})
		return nil
	})
	if err != nil {
		return result, err
	}

	return result, nil
}

// Parser 解析所有文件，产出节点集合。
func (fs Files) Parser() (Nodes, error) {
	nodes := make(Nodes, 0)
	for i := 0; i < len(fs); i++ {
		parserNodes, err := fs[i].parser()
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, parserNodes...)
	}
	return nodes, nil
}
