package mbast

import "strconv"

// Nodes 节点集合。
type Nodes []*Node

// FillNodesAlias 填充别名，解决同名包的冲突。
func (l Nodes) FillNodesAlias() Nodes {
	return l.fillAlias()
}

func (l Nodes) fillAlias() Nodes {
	var aliasMap = make(map[string]string)

	for i := 0; i < len(l); i++ {
		pkgFQN := l[i].PackageFQN
		if i == 0 {
			aliasMap[pkgFQN] = l[i].PackageName
			continue
		}

		if alias, ok := aliasMap[pkgFQN]; ok {
			if alias != l[i].PackageName {
				l[i].PackageAlias = alias
			}
			continue
		}

		if hasValue(aliasMap, l[i].PackageName) {
			pkgAlias := l[i].PackageName + strconv.Itoa(i)
			l[i].PackageAlias = pkgAlias
			aliasMap[pkgFQN] = pkgAlias
			continue
		}

		aliasMap[pkgFQN] = l[i].PackageName
	}
	return l
}

// GetAlisaFQNs 返回模板引用名 -> 包全限定名映射。
func (l Nodes) GetAlisaFQNs() map[string]string {
	res := make(map[string]string)
	for i := 0; i < len(l); i++ {
		res[l[i].GetTplRef()] = l[i].PackageFQN
	}
	return res
}

// hasValue 判断 map 中是否存在值为 v 的项（替代 samber/lo.PickBy）。
func hasValue(m map[string]string, v string) bool {
	for _, value := range m {
		if value == v {
			return true
		}
	}
	return false
}
