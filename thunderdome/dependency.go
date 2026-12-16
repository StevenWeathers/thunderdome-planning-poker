package thunderdome

import (
	"errors"
	"slices"
	"sort"
)

// The scopes a dependency graph can be drawn for
const (
	// DependencyScopeProject is every item of a project that blocks or is blocked by another
	DependencyScopeProject = "project"
	// DependencyScopeRelease is the items of one release, with the chains they are part of
	DependencyScopeRelease = "release"
	// DependencyScopeSprint is the items of one sprint, with the chains they are part of
	DependencyScopeSprint = "sprint"
	// DependencyScopeItem is the chains of a single item
	DependencyScopeItem = "item"
)

// DependencyGraphMaxItems is the most items one dependency graph holds, a larger chain is cut off
const DependencyGraphMaxItems = 500

// ErrDependencyScopeInvalid is returned when the scope is unknown or lacks the release, sprint or item it is about
var ErrDependencyScopeInvalid = errors.New("DEPENDENCY_SCOPE_INVALID")

// DependencyScope says which items a dependency graph starts from
type DependencyScope struct {
	Kind string
	// ID is the release, sprint or item, empty for a project
	ID string
}

// DependencyNode is a work item in a dependency graph, which may belong to another project than the one asked for.
// When the viewer can't open its project it is Restricted and only its key is given.
type DependencyNode struct {
	LinkedItem
	// Type is the name of the item's type
	Type      string          `json:"type"`
	Assignees []*ItemAssignee `json:"assignees"`
	Labels    []string        `json:"labels"`
	// StoryPoints is as written on the item, EstimateHours is its original estimate, 0 when nobody gave one
	StoryPoints   string  `json:"storyPoints"`
	EstimateHours float64 `json:"estimateHours"`
	// Done is set when the item's status is in the done category, such as for canceled work too
	Done bool `json:"done"`
	// BlockedBy lists the unfinished items that block this unfinished item
	BlockedBy []string `json:"blockedBy"`
	// BlocksCount is how many unfinished items wait on this one, directly or through a chain
	BlocksCount int `json:"blocksCount"`
	// InCycle is set when the item is part of a cycle of items that block each other
	InCycle bool `json:"inCycle"`
	// OnCriticalPath is set when the item is on the longest chain of unfinished items
	OnCriticalPath bool `json:"onCriticalPath"`
}

// DependencyEdge reads from the item that blocks to the item that is blocked
type DependencyEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// DependencyGraph is the blocks links between work items, drawn as a directed graph
type DependencyGraph struct {
	Nodes []*DependencyNode `json:"nodes"`
	Edges []*DependencyEdge `json:"edges"`
	// Cycles lists the items of each cycle, which can never be finished in order
	Cycles [][]string `json:"cycles"`
	// CriticalPath is the longest chain of unfinished items, first to do first. It is empty without a chain of two
	// or more, and leaves out items in cycles.
	CriticalPath []string `json:"criticalPath"`
	// CriticalPathHours adds up the original estimates on the critical path, CriticalPathUnestimated counts the items
	// on it that have none
	CriticalPathHours       float64 `json:"criticalPathHours"`
	CriticalPathUnestimated int     `json:"criticalPathUnestimated"`
	// Truncated is set when the chains were larger than DependencyGraphMaxItems
	Truncated bool `json:"truncated"`
}

// Analyze marks which items are blocked, how much work each blocks, the cycles and the critical path. Edges that
// don't join two items of the graph are dropped.
func (g *DependencyGraph) Analyze() {
	nodes := make(map[string]*DependencyNode, len(g.Nodes))
	for _, node := range g.Nodes {
		node.BlockedBy = make([]string, 0)
		node.BlocksCount = 0
		node.InCycle = false
		node.OnCriticalPath = false
		nodes[node.ID] = node
	}

	edges := make([]*DependencyEdge, 0, len(g.Edges))
	next := make(map[string][]string, len(nodes))
	for _, edge := range g.Edges {
		if nodes[edge.From] == nil || nodes[edge.To] == nil {
			continue
		}
		edges = append(edges, edge)
		next[edge.From] = append(next[edge.From], edge.To)
		if !nodes[edge.From].Done && !nodes[edge.To].Done {
			nodes[edge.To].BlockedBy = append(nodes[edge.To].BlockedBy, edge.From)
		}
	}
	g.Edges = edges

	for id := range next {
		slices.Sort(next[id])
	}
	for _, node := range nodes {
		slices.Sort(node.BlockedBy)
	}

	g.Cycles = findCycles(nodes, next)
	for _, cycle := range g.Cycles {
		for _, id := range cycle {
			nodes[id].InCycle = true
		}
	}

	for id, node := range nodes {
		if !node.Done {
			node.BlocksCount = countWaiting(id, nodes, next)
		}
	}

	g.markCriticalPath(nodes, next)
}

// findCycles gives the groups of two or more items that are all reachable from each other, found with Tarjan's
// algorithm, each by key and the groups ordered by their first key
func findCycles(nodes map[string]*DependencyNode, next map[string][]string) [][]string {
	ids := make([]string, 0, len(nodes))
	for id := range nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	index := make(map[string]int, len(nodes))
	low := make(map[string]int, len(nodes))
	onStack := make(map[string]bool, len(nodes))
	stack := make([]string, 0)
	counter := 0
	cycles := make([][]string, 0)

	var visit func(id string)
	visit = func(id string) {
		counter++
		index[id], low[id] = counter, counter
		stack = append(stack, id)
		onStack[id] = true

		for _, to := range next[id] {
			if index[to] == 0 {
				visit(to)
				low[id] = min(low[id], low[to])
			} else if onStack[to] {
				low[id] = min(low[id], index[to])
			}
		}

		if low[id] != index[id] {
			return
		}
		group := make([]string, 0)
		for {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[top] = false
			group = append(group, top)
			if top == id {
				break
			}
		}
		if len(group) > 1 {
			sort.Slice(group, func(a, b int) bool { return nodes[group[a]].ItemKey < nodes[group[b]].ItemKey })
			cycles = append(cycles, group)
		}
	}

	for _, id := range ids {
		if index[id] == 0 {
			visit(id)
		}
	}

	sort.Slice(cycles, func(a, b int) bool { return nodes[cycles[a][0]].ItemKey < nodes[cycles[b][0]].ItemKey })

	return cycles
}

// countWaiting counts the unfinished items that wait on one, through chains of unfinished items
func countWaiting(from string, nodes map[string]*DependencyNode, next map[string][]string) int {
	seen := map[string]bool{from: true}
	queue := []string{from}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, to := range next[id] {
			if !seen[to] && !nodes[to].Done {
				seen[to] = true
				queue = append(queue, to)
			}
		}
	}

	return len(seen) - 1
}

// pathScore ranks chains: the most items, then the most estimated hours, then the lowest keys so it is stable
type pathScore struct {
	items int
	hours float64
}

// markCriticalPath finds the longest chain of unfinished items outside cycles, which is a chain of items that can
// each only start when the one before is done
func (g *DependencyGraph) markCriticalPath(nodes map[string]*DependencyNode, next map[string][]string) {
	g.CriticalPath = make([]string, 0)
	g.CriticalPathHours = 0
	g.CriticalPathUnestimated = 0

	open := func(id string) bool { return !nodes[id].Done && !nodes[id].InCycle }

	// the items are in no cycle, so a depth first search gives them with blockers before what they block
	order := make([]string, 0, len(nodes))
	visited := make(map[string]bool, len(nodes))
	ids := make([]string, 0, len(nodes))
	for id := range nodes {
		if open(id) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)

	var visit func(id string)
	visit = func(id string) {
		visited[id] = true
		for _, to := range next[id] {
			if open(to) && !visited[to] {
				visit(to)
			}
		}
		order = append(order, id)
	}
	for _, id := range ids {
		if !visited[id] {
			visit(id)
		}
	}
	slices.Reverse(order)

	// best[id] is the best chain that ends at id, from[id] the item before it
	best := make(map[string]pathScore, len(order))
	from := make(map[string]string, len(order))
	for _, id := range order {
		if _, ok := best[id]; !ok {
			best[id] = pathScore{items: 1, hours: nodes[id].EstimateHours}
		}
		for _, to := range next[id] {
			if !open(to) {
				continue
			}
			candidate := pathScore{items: best[id].items + 1, hours: best[id].hours + nodes[to].EstimateHours}
			current, found := best[to]
			if !found || candidate.items > current.items ||
				(candidate.items == current.items && candidate.hours > current.hours) ||
				(candidate.items == current.items && candidate.hours == current.hours && from[to] != "" &&
					nodes[id].ItemKey < nodes[from[to]].ItemKey) {
				best[to] = candidate
				from[to] = id
			}
		}
	}

	end := ""
	for _, id := range order {
		score := best[id]
		if end == "" || score.items > best[end].items ||
			(score.items == best[end].items && score.hours > best[end].hours) ||
			(score.items == best[end].items && score.hours == best[end].hours && nodes[id].ItemKey < nodes[end].ItemKey) {
			end = id
		}
	}
	if end == "" || best[end].items < 2 {
		return
	}

	path := make([]string, 0, best[end].items)
	for id := end; id != ""; id = from[id] {
		path = append(path, id)
	}
	slices.Reverse(path)

	for _, id := range path {
		nodes[id].OnCriticalPath = true
		g.CriticalPathHours += nodes[id].EstimateHours
		if nodes[id].EstimateHours == 0 {
			g.CriticalPathUnestimated++
		}
	}
	g.CriticalPath = path
}
