package dag

type Node struct {
	id           string
	dependencies []*Node // 当前节点依赖的前置节点
	dependents   []*Node // 依赖当前节点的后置节点
}

func NewNode(id string) *Node {
	return &Node{
		id:           id,
		dependencies: make([]*Node, 0),
		dependents:   make([]*Node, 0),
	}
}
