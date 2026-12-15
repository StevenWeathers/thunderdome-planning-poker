package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func depNode(key string, hours float64, done bool) *DependencyNode {
	return &DependencyNode{
		LinkedItem:    LinkedItem{ID: key, ItemKey: key},
		EstimateHours: hours,
		Done:          done,
	}
}

func depGraph(nodes []*DependencyNode, edges ...[2]string) *DependencyGraph {
	graph := &DependencyGraph{Nodes: nodes}
	for _, edge := range edges {
		graph.Edges = append(graph.Edges, &DependencyEdge{From: edge[0], To: edge[1]})
	}
	graph.Analyze()

	return graph
}

func depByID(graph *DependencyGraph, id string) *DependencyNode {
	for _, node := range graph.Nodes {
		if node.ID == id {
			return node
		}
	}

	return nil
}

func TestDependencyGraphAnalyze(t *testing.T) {
	t.Run("an empty graph has nothing marked", func(t *testing.T) {
		graph := depGraph(nil)
		assert.Empty(t, graph.CriticalPath)
		assert.Empty(t, graph.Cycles)
	})

	t.Run("blocked items name their unfinished blockers", func(t *testing.T) {
		graph := depGraph(
			[]*DependencyNode{depNode("A-1", 0, false), depNode("A-2", 0, true), depNode("A-3", 0, false)},
			[2]string{"A-1", "A-3"}, [2]string{"A-2", "A-3"},
		)
		assert.Equal(t, []string{"A-1"}, depByID(graph, "A-3").BlockedBy)
		assert.Empty(t, depByID(graph, "A-1").BlockedBy)
	})

	t.Run("a finished blocker blocks nothing", func(t *testing.T) {
		graph := depGraph(
			[]*DependencyNode{depNode("A-1", 0, true), depNode("A-2", 0, false)}, [2]string{"A-1", "A-2"},
		)
		assert.Empty(t, depByID(graph, "A-2").BlockedBy)
		assert.Equal(t, 0, depByID(graph, "A-1").BlocksCount)
		assert.Empty(t, graph.CriticalPath)
	})

	t.Run("counts the work waiting on an item through a chain", func(t *testing.T) {
		graph := depGraph(
			[]*DependencyNode{
				depNode("A-1", 0, false), depNode("A-2", 0, false), depNode("A-3", 0, false), depNode("A-4", 0, false),
			},
			[2]string{"A-1", "A-2"}, [2]string{"A-1", "A-3"}, [2]string{"A-2", "A-4"}, [2]string{"A-3", "A-4"},
		)
		assert.Equal(t, 3, depByID(graph, "A-1").BlocksCount)
		assert.Equal(t, 1, depByID(graph, "A-2").BlocksCount)
		assert.Equal(t, 0, depByID(graph, "A-4").BlocksCount)
	})

	t.Run("finds cycles and keeps them off the critical path", func(t *testing.T) {
		graph := depGraph(
			[]*DependencyNode{
				depNode("A-1", 0, false), depNode("A-2", 0, false), depNode("A-3", 0, false), depNode("A-4", 0, false),
			},
			[2]string{"A-1", "A-2"}, [2]string{"A-2", "A-1"}, [2]string{"A-3", "A-4"},
		)
		require.Len(t, graph.Cycles, 1)
		assert.Equal(t, []string{"A-1", "A-2"}, graph.Cycles[0])
		assert.True(t, depByID(graph, "A-1").InCycle)
		assert.False(t, depByID(graph, "A-3").InCycle)
		assert.Equal(t, []string{"A-3", "A-4"}, graph.CriticalPath)
	})

	t.Run("the critical path is the longest chain", func(t *testing.T) {
		graph := depGraph(
			[]*DependencyNode{
				depNode("A-1", 2, false), depNode("A-2", 3, false), depNode("A-3", 0, false), depNode("A-4", 5, false),
				depNode("A-5", 1, false),
			},
			[2]string{"A-1", "A-2"}, [2]string{"A-2", "A-3"}, [2]string{"A-1", "A-4"}, [2]string{"A-3", "A-5"},
		)
		assert.Equal(t, []string{"A-1", "A-2", "A-3", "A-5"}, graph.CriticalPath)
		assert.InDelta(t, 6.0, graph.CriticalPathHours, 0.001)
		assert.Equal(t, 1, graph.CriticalPathUnestimated)
		assert.True(t, depByID(graph, "A-3").OnCriticalPath)
		assert.False(t, depByID(graph, "A-4").OnCriticalPath)
	})

	t.Run("equal chains go by estimate", func(t *testing.T) {
		graph := depGraph(
			[]*DependencyNode{depNode("A-1", 1, false), depNode("A-2", 1, false), depNode("A-3", 9, false)},
			[2]string{"A-1", "A-2"}, [2]string{"A-1", "A-3"},
		)
		assert.Equal(t, []string{"A-1", "A-3"}, graph.CriticalPath)
	})

	t.Run("drops edges to items that are not in the graph", func(t *testing.T) {
		graph := depGraph([]*DependencyNode{depNode("A-1", 0, false)}, [2]string{"A-1", "gone"})
		assert.Empty(t, graph.Edges)
	})
}
