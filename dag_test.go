package main

import (
	"reflect"
	"testing"

	"github.com/xupin/dag/dag"
)

func TestDAGExecute(t *testing.T) {
	dag := dag.New()

	// 添加节点
	dag.AddNode("A")
	dag.AddNode("B")
	dag.AddNode("C")
	dag.AddNode("D")

	// 添加依赖
	// B、C 依赖 A
	// D 依赖 B、C
	if err := dag.AddDependency("A", "B"); err != nil {
		t.Fatal(err)
	}
	if err := dag.AddDependency("A", "C"); err != nil {
		t.Fatal(err)
	}
	if err := dag.AddDependency("B", "D"); err != nil {
		t.Fatal(err)
	}
	if err := dag.AddDependency("C", "D"); err != nil {
		t.Fatal(err)
	}

	order, err := dag.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 允许的合法拓扑顺序
	validOrders := [][]string{
		{"A", "B", "C", "D"},
		{"A", "C", "B", "D"},
	}

	ok := false
	for _, v := range validOrders {
		if reflect.DeepEqual(order, v) {
			ok = true
			break
		}
	}

	if !ok {
		t.Fatalf("invalid execution order: %v", order)
	}
}

func TestDAGCycleDetected(t *testing.T) {
	dag := dag.New()

	dag.AddNode("A")
	dag.AddNode("B")
	dag.AddNode("C")

	_ = dag.AddDependency("A", "B")
	_ = dag.AddDependency("B", "C")
	_ = dag.AddDependency("C", "A") // 构成环

	_, err := dag.Execute()
	if err == nil {
		t.Fatal("expected cycle detection error, got nil")
	}
}
