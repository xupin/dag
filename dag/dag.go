package dag

import "errors"

type dag struct {
	nodes map[string]*Node
}

func New() *dag {
	return &dag{
		nodes: make(map[string]*Node, 0),
	}
}

// 添加节点
func (d *dag) AddNode(id string) {
	if _, exists := d.nodes[id]; exists {
		return
	}
	d.nodes[id] = NewNode(id)
}

// 添加依赖
func (d *dag) AddDependency(from, to string) (err error) {
	fromNode, ok := d.nodes[from]
	if !ok {
		return errors.New("node not found")
	}
	toNode, ok := d.nodes[to]
	if !ok {
		return errors.New("node not found")
	}
	fromNode.dependents = append(fromNode.dependents, toNode)
	toNode.dependencies = append(toNode.dependencies, fromNode)
	return
}

func (d *dag) Execute() (nodeIds []string, err error) {
	// 入度
	inDegree := make(map[string]int)
	for id, node := range d.nodes {
		inDegree[id] = len(node.dependencies)
	}

	// 初始化队列
	queue := make([]string, 0)
	for id, dependNum := range inDegree {
		if dependNum != 0 {
			continue
		}
		queue = append(queue, id)
	}

	// bfs + kahn
	for len(queue) > 0 {
		// 出队
		id := queue[0]
		queue = queue[1:]

		// 影响后置节点
		curNode := d.nodes[id]
		for _, depend := range curNode.dependents {
			inDegree[depend.id]--
			if inDegree[depend.id] != 0 {
				continue
			}
			queue = append(queue, depend.id)
		}
		nodeIds = append(nodeIds, id)
	}

	// 如果没处理完所有节点，说明有环
	if len(nodeIds) != len(d.nodes) {
		return nil, errors.New("cycle detected in DAG")
	}

	return
}
