package mbast

import (
	"strconv"
	"strings"

	"github.com/maliboot/maligo/route/mbast/attribute"
)

// Node 扫描出的一个类型或函数节点。
type Node struct {
	Name         string
	PackageName  string
	PackageAlias string
	PackageFQN   string
	Type         Type
	Receiver     *Node
	Attributes   []attribute.Attribute
}

// NewNodeFromString 从 "pkg/path/Type" 形式的字符串构造节点。
func NewNodeFromString(name string, nodeType Type, nodeAttrs []attribute.Attribute) *Node {
	if !strings.Contains(name, "/") {
		return &Node{
			Name:       name,
			Type:       nodeType,
			Attributes: nodeAttrs,
		}
	}

	nameSlice := strings.Split(name, "/")
	nameSliceLen := len(nameSlice)
	return &Node{
		Name:         nameSlice[nameSliceLen-1],
		PackageName:  nameSlice[nameSliceLen-2],
		PackageAlias: "",
		PackageFQN:   strings.Join(nameSlice[:nameSliceLen-1], "/"),
		Type:         nodeType,
		Attributes:   nodeAttrs,
	}
}

// ResetAlias 在同包名冲突时给节点分配别名。
func (n *Node) ResetAlias(nodes []*Node) *Node {
	pkgNames := make(map[string]int)
	nodeListLen := len(nodes)
	for i := 0; i < nodeListLen; i++ {
		if n.PackageFQN == nodes[i].PackageFQN {
			n.PackageAlias = nodes[i].PackageAlias
			return n
		}
		pkgNames[nodes[i].PackageName] = 1
	}

	if _, ok := pkgNames[n.PackageName]; ok {
		n.PackageAlias = n.PackageName + strconv.Itoa(nodeListLen+1)
	}
	return n
}

// GetTplRef 返回模板引用名，如 "user.UserController"。
func (n *Node) GetTplRef() string {
	return n.GetTplRefPrefix() + "." + n.Name
}

// GetTplRefPrefix 返回包别名或包名。
func (n *Node) GetTplRefPrefix() string {
	if n.PackageAlias != "" {
		return n.PackageAlias
	}
	return n.PackageName
}
