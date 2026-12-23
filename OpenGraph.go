package gopengraph

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/TheManticoreProject/gopengraph/edge"
	"github.com/TheManticoreProject/gopengraph/node"
	"github.com/TheManticoreProject/gopengraph/properties"
)

// OpenGraph struct for managing a graph structure compatible with BloodHound OpenGraph.
//
// Follows BloodHound OpenGraph schema requirements and best practices.
//
// Sources:
// - https://bloodhound.specterops.io/opengraph/developer/graph-data
// - https://bloodhound.specterops.io/opengraph/developer/best-practices
type OpenGraph struct {
	nodes      map[string]*node.Node
	edges      []*edge.Edge
	sourceKind string
}

// NewOpenGraph creates a new OpenGraph instance
func NewOpenGraph(sourceKind string) *OpenGraph {
	return &OpenGraph{
		nodes:      make(map[string]*node.Node),
		edges:      make([]*edge.Edge, 0),
		sourceKind: sourceKind,
	}
}

// Edges operations

// AddEdge adds an edge to the graph after performing validation checks.
//
// It verifies that both the start and end nodes referenced by the edge exist in the graph,
// and that the edge is not a duplicate of an existing edge. If any validation fails,
// the edge is not added.
//
// Arguments:
//
//	edge *edge.Edge: The edge to be added to the graph.
//
// Returns:
//
//	bool: True if the edge was successfully added, false if validation failed
//	      (e.g., nodes do not exist or the edge is a duplicate).
func (g *OpenGraph) AddEdge(e *edge.Edge) bool {
	// Verify both endpoints exist, but only for endpoints resolved by node id.
	// name- and property-matched endpoints are resolved by BloodHound at
	// ingestion time and cannot be validated against the local node set.
	start := e.GetStart()
	if start.GetMatchBy() == edge.MatchByID {
		if _, exists := g.nodes[start.GetValue()]; !exists {
			return false
		}
	}
	end := e.GetEnd()
	if end.GetMatchBy() == edge.MatchByID {
		if _, exists := g.nodes[end.GetValue()]; !exists {
			return false
		}
	}

	// Check for duplicate edge
	for _, existing := range g.edges {
		if existing.Equal(e) {
			return false
		}
	}

	return g.AddEdgeWithoutValidation(e)
}

// AddEdgeWithoutValidation adds an edge to the graph without validating the nodes.
//
// This is a convenience function for adding edges without the validation checks performed by AddEdge.
// It is useful when you are sure that the nodes and edge already exist in the graph,
// or when you want to add an edge without performing the validation checks.
//
// Arguments:
//
//	edge *edge.Edge: The edge to be added to the graph.
//
// Returns:
//
//	bool: True if the edge was successfully added.
func (g *OpenGraph) AddEdgeWithoutValidation(edge *edge.Edge) bool {
	g.edges = append(g.edges, edge)
	return true
}

// Nodes operations

// AddNode adds a node to the graph after performing validation checks.
//
// It verifies that the node does not already exist in the graph,
// and that the node has a valid ID. If any validation fails,
// the node is not added.
//
// Arguments:
//
//	node *node.Node: The node to be added to the graph.
//
// Returns:
//
//	bool: True if the node was successfully added, false if validation failed
//	      (e.g., node already exists or has an invalid ID).
func (g *OpenGraph) AddNode(node *node.Node) bool {
	if node == nil || node.GetID() == "" {
		return false
	}
	if _, exists := g.nodes[node.GetID()]; exists {
		return false
	}

	// Add source kind if specified and not already present
	if g.sourceKind != "" && !node.HasKind(g.sourceKind) {
		node.AddKind(g.sourceKind)
	}

	return g.AddNodeWithoutValidation(node)
}

// AddNodeWithoutValidation adds a node to the graph without validating the node.
//
// This is a convenience function for adding nodes without the validation checks performed by AddNode.
// It is useful when you are sure that the node already exists in the graph,
// or when you want to add a node without performing the validation checks.
//
// Arguments:
//
//	node *node.Node: The node to be added to the graph.
//
// Returns:
//
//	bool: True if the node was successfully added.
func (g *OpenGraph) AddNodeWithoutValidation(node *node.Node) bool {
	g.nodes[node.GetID()] = node
	return true
}

// RemoveNodeByID removes a node and its associated edges after performing validation checks.
//
// It verifies that the node exists in the graph,
// and that the node has a valid ID. If any validation fails,
// the node is not removed.
//
// Arguments:
//
//	id string: The ID of the node to be removed from the graph.
//
// Returns:
//
//	bool: True if the node was successfully removed, false if validation failed
//	      (e.g., node does not exist or has an invalid ID).
func (g *OpenGraph) RemoveNodeByID(id string) bool {
	if _, exists := g.nodes[id]; !exists {
		return false
	}

	delete(g.nodes, id)

	// Remove associated edges
	newEdges := make([]*edge.Edge, 0)
	for _, e := range g.edges {
		if !endpointMatchesID(e.GetStart(), id) && !endpointMatchesID(e.GetEnd(), id) {
			newEdges = append(newEdges, e)
		}
	}
	g.edges = newEdges

	return true
}

// HasNode checks if a node exists in the graph after performing validation checks.
//
// It verifies that the node exists in the graph,
// and that the node has a valid ID. If any validation fails,
// the node is not returned.
//
// Arguments:
//
//	n *node.Node: The node to check for existence in the graph.
//
// Returns:
//
//	bool: True if the node exists in the graph, false if validation failed
//	           (e.g., node does not exist or has an invalid ID).
func (g *OpenGraph) HasNode(n *node.Node) bool {
	for _, node := range g.nodes {
		if node.Equal(n) {
			return true
		}
	}
	return false
}

// GetNode returns a node by ID after performing validation checks.
//
// It verifies that the node exists in the graph,
// and that the node has a valid ID. If any validation fails,
// the node is not returned.
//
// Arguments:
//
//	id string: The ID of the node to be returned from the graph.
//
// Returns:
//
//	*node.Node: The node if it exists, nil if validation failed
//	             (e.g., node does not exist or has an invalid ID).
func (g *OpenGraph) GetNode(id string) *node.Node {
	return g.nodes[id]
}

// GetNodesByKind returns all nodes of a specific kind after performing validation checks.
//
// It verifies that the kind is valid,
// and that the nodes exist in the graph. If any validation fails,
// the nodes are not returned.
//
// Arguments:
//
//	kind string: The kind of nodes to be returned from the graph.
//
// Returns:
//
//	[]*node.Node: The nodes if they exist, nil if validation failed
//	              (e.g., kind is not valid or nodes do not exist).
func (g *OpenGraph) GetNodesByKind(kind string) []*node.Node {
	var nodes []*node.Node
	for _, n := range g.nodes {
		if n.HasKind(kind) {
			nodes = append(nodes, n)
		}
	}
	return nodes
}

// HasEdge checks if an edge exists in the graph after performing validation checks.
//
// It verifies that the edge exists in the graph,
// and that the edge has a valid ID. If any validation fails,
// the edge is not returned.
//
// Arguments:
//
//	e *edge.Edge: The edge to check for existence in the graph.
//
// Returns:
//
//	bool: True if the edge exists in the graph, false if validation failed
//	           (e.g., edge does not exist or has an invalid ID).
func (g *OpenGraph) HasEdge(e *edge.Edge) bool {
	for _, edge := range g.edges {
		if edge.Equal(e) {
			return true
		}
	}
	return false
}

// GetEdgesByKind returns all edges of a specific kind after performing validation checks.
//
// It verifies that the kind is valid,
// and that the edges exist in the graph. If any validation fails,
// the edges are not returned.
//
// Arguments:
//
//	kind string: The kind of edges to be returned from the graph.
//
// Returns:
//
//	[]*edge.Edge: The edges if they exist, nil if validation failed
//	              (e.g., kind is not valid or edges do not exist).
func (g *OpenGraph) GetEdgesByKind(kind string) []*edge.Edge {
	var edges []*edge.Edge
	for _, e := range g.edges {
		if e.GetKind() == kind {
			edges = append(edges, e)
		}
	}
	return edges
}

// GetEdgesFromNode returns all edges starting from a node after performing validation checks.
//
// It verifies that the node exists in the graph,
// and that the node has a valid ID. If any validation fails,
// the edges are not returned.
//
// Arguments:
//
//	id string: The ID of the node to get edges from.
//
// Returns:
//
//	[]*edge.Edge: The edges if they exist, nil if validation failed
//	              (e.g., node does not exist or has an invalid ID).
func (g *OpenGraph) GetEdgesFromNode(id string) []*edge.Edge {
	var edges []*edge.Edge
	for _, e := range g.edges {
		if endpointMatchesID(e.GetStart(), id) {
			edges = append(edges, e)
		}
	}
	return edges
}

// GetEdgesToNode returns all edges ending at a node after performing validation checks.
//
// It verifies that the node exists in the graph,
// and that the node has a valid ID. If any validation fails,
// the edges are not returned.
//
// Arguments:
//
//	id string: The ID of the node to get edges to.
//
// Returns:
//
//	[]*edge.Edge: The edges if they exist, nil if validation failed
//	              (e.g., node does not exist or has an invalid ID).
func (g *OpenGraph) GetEdgesToNode(id string) []*edge.Edge {
	var edges []*edge.Edge
	for _, e := range g.edges {
		if endpointMatchesID(e.GetEnd(), id) {
			edges = append(edges, e)
		}
	}
	return edges
}

func endpointMatchesID(endpoint edge.Endpoint, id string) bool {
	return endpoint.GetMatchBy() == edge.MatchByID && endpoint.GetValue() == id
}

// localNodeID returns the ID of an explicitly referenced local node.
func (g *OpenGraph) localNodeID(endpoint edge.Endpoint) (string, bool) {
	if endpoint.GetMatchBy() != edge.MatchByID {
		return "", false
	}
	id := endpoint.GetValue()
	_, exists := g.nodes[id]
	return id, exists
}

// Metadata operations

// GetSourceKind returns the source kind of the graph after performing validation checks.
//
// It verifies that the source kind exists in the graph,
// and that the source kind has a valid ID. If any validation fails,
// the source kind is not returned.
//
// Returns:
//
//	string: The source kind if it exists, nil if validation failed
//	           (e.g., source kind does not exist or has an invalid ID).
func (g *OpenGraph) GetSourceKind() string {
	return g.sourceKind
}

// SetSourceKind sets the source kind of the graph after performing validation checks.
//
// It verifies that the source kind exists in the graph,
// and that the source kind has a valid ID. If any validation fails,
// the source kind is not set.
//
// Arguments:
//
//	sourceKind string: The source kind to set for the graph.
//
// Returns:
//
//	string: The source kind if it exists, nil if validation failed
//	           (e.g., source kind does not exist or has an invalid ID).
func (g *OpenGraph) SetSourceKind(sourceKind string) {
	g.sourceKind = sourceKind
}

// Graph operations

// FindPaths finds all paths between two nodes using BFS after performing validation checks.
// Paths are distinct sequences of node IDs with no repeated node.
//
// It verifies that the start and end nodes exist in the graph,
// and that the start and end nodes have valid IDs. If any validation fails,
// the paths are not returned.
//
// Arguments:
//
//	startID string: The ID of the start node.
//	endID string: The ID of the end node.
//	maxDepth int: The maximum depth of the paths to find.
//
// Returns:
//
//	[][]string: The paths if they exist, nil if validation failed
//	             (e.g., start or end node does not exist or has an invalid ID).
func (g *OpenGraph) FindPaths(startID, endID string, maxDepth int) [][]string {
	if _, exists := g.nodes[startID]; !exists {
		return nil
	}
	if _, exists := g.nodes[endID]; !exists {
		return nil
	}

	if startID == endID {
		return [][]string{{startID}}
	}

	var paths [][]string
	queue := [][]string{{startID}}
	for len(queue) > 0 && len(queue[0]) <= maxDepth {
		current := queue[0]
		queue = queue[1:]

		seenNeighbors := make(map[string]bool)
		for _, e := range g.GetEdgesFromNode(current[len(current)-1]) {
			nextID, local := g.localNodeID(e.GetEnd())
			if !local || seenNeighbors[nextID] || slices.Contains(current, nextID) {
				continue
			}
			seenNeighbors[nextID] = true
			nextPath := append(slices.Clone(current), nextID)
			if nextID == endID {
				paths = append(paths, nextPath)
			} else if len(nextPath) <= maxDepth {
				queue = append(queue, nextPath)
			}
		}
	}

	return paths
}

// GetConnectedComponents finds all connected components after performing validation checks.
//
// It verifies that the nodes exist in the graph,
// and that the nodes have valid IDs. If any validation fails,
// the connected components are not returned.
//
// Arguments:
//
// Returns:
//
//	[]map[string]bool: The connected components if they exist, nil if validation failed
//	                   (e.g., nodes do not exist or have an invalid ID).
func (g *OpenGraph) GetConnectedComponents() []map[string]bool {
	visited := make(map[string]bool)
	var components []map[string]bool

	for nodeID := range g.nodes {
		if !visited[nodeID] {
			component := make(map[string]bool)
			stack := []string{nodeID}

			for len(stack) > 0 {
				current := stack[len(stack)-1]
				stack = stack[:len(stack)-1]

				if !visited[current] {
					visited[current] = true
					component[current] = true

					// Add adjacent nodes
					for _, e := range g.GetEdgesFromNode(current) {
						if id, local := g.localNodeID(e.GetEnd()); local && !visited[id] {
							stack = append(stack, id)
						}
					}
					for _, e := range g.GetEdgesToNode(current) {
						if id, local := g.localNodeID(e.GetStart()); local && !visited[id] {
							stack = append(stack, id)
						}
					}
				}
			}
			components = append(components, component)
		}
	}

	return components
}

// ValidateGraph checks for common graph issues after performing validation checks.
//
// It verifies that the edges and nodes exist in the graph,
// and that the edges and nodes have valid IDs. If any validation fails,
// the errors are not returned.
//
// Arguments:
//
// Returns:
//
//	[]string: The errors if they exist, nil if validation failed
//	           (e.g., edges or nodes do not exist or have an invalid ID).
func (g *OpenGraph) ValidateGraph() []string {
	var errors []string

	// Check for orphaned edges. Only id-matched endpoints reference local nodes;
	// name- and property-matched endpoints are resolved at ingestion time.
	for _, e := range g.edges {
		start := e.GetStart()
		if start.GetMatchBy() == edge.MatchByID {
			if _, exists := g.nodes[start.GetValue()]; !exists {
				errors = append(errors, fmt.Sprintf("Edge %s references non-existent start node: %s",
					e.GetKind(), start.GetValue()))
			}
		}
		end := e.GetEnd()
		if end.GetMatchBy() == edge.MatchByID {
			if _, exists := g.nodes[end.GetValue()]; !exists {
				errors = append(errors, fmt.Sprintf("Edge %s references non-existent end node: %s",
					e.GetKind(), end.GetValue()))
			}
		}
	}

	// Check for isolated nodes
	var isolatedNodes []string
	for id := range g.nodes {
		if len(g.GetEdgesFromNode(id)) == 0 && len(g.GetEdgesToNode(id)) == 0 {
			isolatedNodes = append(isolatedNodes, id)
		}
	}

	if len(isolatedNodes) > 0 {
		errors = append(errors, fmt.Sprintf("Found %d isolated nodes: %v",
			len(isolatedNodes), isolatedNodes))
	}

	return errors
}

// Graph exports

// ExportJSON exports the graph to JSON format after performing validation checks.
//
// It verifies that the nodes and edges exist in the graph,
// and that the nodes and edges have valid IDs. If any validation fails,
// the JSON is not returned.
//
// Arguments:
//
// includeMetadata bool: Whether to include metadata in the JSON.
//
// Returns:
//
//	string: The JSON if it exists, nil if validation failed
//	        (e.g., nodes or edges do not exist or have an invalid ID).
//	error: An error if the JSON is not returned.
func (g *OpenGraph) ExportJSON(includeMetadata bool) (string, error) {
	if includeMetadata && node.IsReservedKind(g.sourceKind) {
		return "", fmt.Errorf("source_kind %q must not use the reserved tag_ prefix", g.sourceKind)
	}

	graphData := make(map[string]interface{})
	graphContent := make(map[string]interface{})

	// Convert nodes to dict format
	// Initialize nodesData as an empty slice (not nil) so it marshals to [] instead of null if no nodes exist.
	nodesData := make([]map[string]interface{}, 0, len(g.nodes))
	for _, n := range g.nodes {
		nodesData = append(nodesData, n.ToDict())
	}
	graphContent["nodes"] = nodesData

	// Convert edges to dict format
	// Initialize edgesData as an empty slice (not nil) so it marshals to [] instead of null if no edges exist.
	// The original `var edgesData []map[string]interface{}` declares a nil slice.
	// If `g.edges` is empty, the loop is skipped, and `edgesData` remains nil,
	// which `json.Marshal` converts to `null`.
	// By using `make([]map[string]interface{}, 0)`, it's explicitly an empty slice,
	// which `json.Marshal` converts to `[]`.
	edgesData := make([]map[string]interface{}, 0, len(g.edges))
	for _, e := range g.edges {
		edgesData = append(edgesData, e.ToDict())
	}
	graphContent["edges"] = edgesData

	graphData["graph"] = graphContent

	if includeMetadata && g.sourceKind != "" {
		graphData["metadata"] = map[string]interface{}{
			"source_kind": g.sourceKind,
		}
	}

	jsonData, err := json.MarshalIndent(graphData, "", "  ")
	if err != nil {
		return "", err
	}

	return string(jsonData), nil
}

// ExportToFile exports the graph to a JSON file after performing validation checks.
//
// It verifies that the nodes and edges exist in the graph,
// and that the nodes and edges have valid IDs. If any validation fails,
// the file is not written.
//
// Arguments:
//
//	filename string: The name of the file to export the graph to.
//
// Returns:
//
//	error: An error if the file is not written.
func (g *OpenGraph) ExportToFile(filename string) error {
	jsonData, err := g.ExportJSON(true)
	if err != nil {
		return err
	}

	return os.WriteFile(filename, []byte(jsonData), 0644)
}

// Graph imports

func importProperties(values map[string]interface{}) (*properties.Properties, error) {
	props := properties.NewProperties()
	for key, value := range values {
		if !props.IsPropertyValueValid(value) {
			return nil, fmt.Errorf("invalid property %q: unsupported value of type %T", key, value)
		}
		props.SetProperty(key, value)
	}
	return props, nil
}

func decodeJSONWithNumbers(data string, target interface{}) error {
	decoder := json.NewDecoder(strings.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if strings.Trim(data[decoder.InputOffset():], " \t\r\n") != "" {
		return fmt.Errorf("unexpected data after JSON value")
	}
	return nil
}

// FromJSON imports graph data from a JSON string and appends it to the current graph.
//
// It expects JSON following the BloodHound OpenGraph schema. Nodes are added first,
// followed by edges. Existing nodes are left unchanged and duplicate edges are skipped.
// Imported edges can reference nodes outside the local graph.
// JSON numbers in properties and property matchers are stored as json.Number
// to preserve their precision.
//
// If metadata.source_kind is present and the current graph has no source kind set,
// it will be adopted. An error leaves the graph unchanged.
func (g *OpenGraph) FromJSON(jsonData string) error {
	// Temporary structures to unmarshal incoming JSON
	type ogNode struct {
		ID         string                 `json:"id"`
		Kinds      []string               `json:"kinds"`
		Properties map[string]interface{} `json:"properties"`
	}
	type propertyMatcher struct {
		Key      string      `json:"key"`
		Operator string      `json:"operator"`
		Value    interface{} `json:"value"`
	}
	type endpoint struct {
		Value            json.RawMessage `json:"value"`
		MatchBy          string          `json:"match_by"`
		Kind             string          `json:"kind"`
		PropertyMatchers json.RawMessage `json:"property_matchers"`
	}
	type ogEdge struct {
		Kind       string                 `json:"kind"`
		Start      endpoint               `json:"start"`
		End        endpoint               `json:"end"`
		Properties map[string]interface{} `json:"properties"`
	}

	// buildEndpoint converts a decoded endpoint into an edge.Endpoint, defaulting
	// to id matching when match_by is omitted.
	buildEndpoint := func(ep endpoint) (edge.Endpoint, error) {
		matchBy := ep.MatchBy
		if matchBy == "" {
			matchBy = edge.MatchByID
		}
		switch matchBy {
		case edge.MatchByID, edge.MatchByName:
			if ep.PropertyMatchers != nil {
				return edge.Endpoint{}, fmt.Errorf("property_matchers is forbidden with match_by %q", matchBy)
			}
			var value string
			if ep.Value != nil {
				if err := json.Unmarshal(ep.Value, &value); err != nil {
					return edge.Endpoint{}, fmt.Errorf("invalid value: %w", err)
				}
			}
			if matchBy == edge.MatchByID {
				return edge.NewEndpointByIDWithKind(value, ep.Kind), nil
			}
			return edge.NewEndpointByName(value, ep.Kind), nil
		case edge.MatchByProperty:
			if ep.Value != nil {
				return edge.Endpoint{}, fmt.Errorf("value is forbidden with match_by %q", matchBy)
			}
			var decoded []propertyMatcher
			if ep.PropertyMatchers != nil {
				if err := decodeJSONWithNumbers(string(ep.PropertyMatchers), &decoded); err != nil {
					return edge.Endpoint{}, fmt.Errorf("invalid property_matchers: %w", err)
				}
			}
			matchers := make([]edge.PropertyMatcher, 0, len(decoded))
			for _, m := range decoded {
				matchers = append(matchers, edge.PropertyMatcher{Key: m.Key, Operator: m.Operator, Value: m.Value})
			}
			return edge.NewEndpointByProperty(matchers, ep.Kind), nil
		default:
			return edge.Endpoint{}, fmt.Errorf("unsupported match_by '%s'", ep.MatchBy)
		}
	}
	type ogGraph struct {
		Nodes []ogNode `json:"nodes"`
		Edges []ogEdge `json:"edges"`
	}
	var openGraphDocument struct {
		Graph    ogGraph         `json:"graph"`
		Metadata json.RawMessage `json:"metadata"`
	}

	if err := decodeJSONWithNumbers(jsonData, &openGraphDocument); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	if openGraphDocument.Graph.Nodes == nil {
		return fmt.Errorf("graph.nodes must be an array")
	}
	if openGraphDocument.Graph.Edges == nil {
		return fmt.Errorf("graph.edges must be an array")
	}

	var sourceKind string
	if openGraphDocument.Metadata != nil {
		var metadata map[string]json.RawMessage
		if err := json.Unmarshal(openGraphDocument.Metadata, &metadata); err != nil {
			return fmt.Errorf("metadata must be an object: %w", err)
		}
		if metadata == nil {
			return fmt.Errorf("metadata must be an object")
		}
		for key, value := range metadata {
			if key != "source_kind" {
				return fmt.Errorf("unsupported metadata field %q", key)
			}
			if err := json.Unmarshal(value, &sourceKind); err != nil {
				return fmt.Errorf("invalid metadata.source_kind: %w", err)
			}
		}
	}
	if node.IsReservedKind(sourceKind) {
		return fmt.Errorf("source_kind %q must not use the reserved tag_ prefix", sourceKind)
	}

	// Stage collection changes independently. Import only mutates newly built
	// nodes, so the existing node and edge objects can be shared.
	staged := NewOpenGraph(g.sourceKind)
	maps.Copy(staged.nodes, g.nodes)
	staged.edges = slices.Clone(g.edges)

	// Adopt source_kind if not already set
	if staged.sourceKind == "" {
		staged.sourceKind = sourceKind
	}

	// Import nodes first
	for i, n := range openGraphDocument.Graph.Nodes {
		if n.Kinds == nil {
			return fmt.Errorf("graph.nodes[%d].kinds must be an array", i)
		}
		props, err := importProperties(n.Properties)
		if err != nil {
			return fmt.Errorf("graph.nodes[%d] (node %q): %w", i, n.ID, err)
		}

		newNode, err := node.NewNode(n.ID, append([]string{}, n.Kinds...), props)
		if err != nil {
			return fmt.Errorf("invalid node '%s': %w", n.ID, err)
		}
		// Append semantics: skip duplicates silently
		_ = staged.AddNode(newNode)
	}

	// Then import edges
	for i, e := range openGraphDocument.Graph.Edges {
		startEndpoint, err := buildEndpoint(e.Start)
		if err != nil {
			return fmt.Errorf("invalid start endpoint for edge kind '%s': %w", e.Kind, err)
		}
		endEndpoint, err := buildEndpoint(e.End)
		if err != nil {
			return fmt.Errorf("invalid end endpoint for edge kind '%s': %w", e.Kind, err)
		}

		props, err := importProperties(e.Properties)
		if err != nil {
			return fmt.Errorf("graph.edges[%d] (edge of kind %q): %w", i, e.Kind, err)
		}

		newEdge, err := edge.NewEdgeWithEndpoints(startEndpoint, endEndpoint, e.Kind, props)
		if err != nil {
			return fmt.Errorf("invalid edge (kind '%s'): %w", e.Kind, err)
		}
		// Imported edges may refer to nodes supplied in another payload.
		if !staged.HasEdge(newEdge) {
			staged.AddEdgeWithoutValidation(newEdge)
		}
	}

	*g = *staged

	return nil
}

// FromJSONFile imports graph data from a JSON file and appends it to the current graph.
//
// It reads the file content and delegates to FromJSON.
func (g *OpenGraph) FromJSONFile(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed to read file '%s': %w", filename, err)
	}
	return g.FromJSON(string(data))
}

// Graph infos

// GetNodeCount returns the total number of nodes after performing validation checks.
//
// It verifies that the nodes exist in the graph,
// and that the nodes have valid IDs. If any validation fails,
// the node count is not returned.
//
// Arguments:
//
// Returns:
//
//	int: The number of nodes if they exist, nil if validation failed
//	     (e.g., nodes do not exist or have an invalid ID).
func (g *OpenGraph) GetNodeCount() int {
	return len(g.nodes)
}

// GetEdgeCount returns the total number of edges after performing validation checks.
//
// It verifies that the edges exist in the graph,
// and that the edges have valid IDs. If any validation fails,
// the edge count is not returned.
//
// Arguments:
//
// Returns:
//
//	int: The number of edges if they exist, nil if validation failed
//	     (e.g., edges do not exist or have an invalid ID).
func (g *OpenGraph) GetEdgeCount() int {
	return len(g.edges)
}

// Clear removes all nodes and edges after performing validation checks.
//
// It verifies that the nodes and edges exist in the graph,
// and that the nodes and edges have valid IDs. If any validation fails,
// the nodes and edges are not removed.
//
// Arguments:
//
// Returns:
//
//	nil: If the nodes and edges were successfully removed, nil if validation failed
//	     (e.g., nodes or edges do not exist or have an invalid ID).
func (g *OpenGraph) Clear() {
	g.nodes = make(map[string]*node.Node)
	g.edges = make([]*edge.Edge, 0)
}

// Len returns the total number of nodes and edges after performing validation checks.
//
// It verifies that the nodes and edges exist in the graph,
// and that the nodes and edges have valid IDs. If any validation fails,
// the length is not returned.
//
// Arguments:
//
// Returns:
//
//	int: The total number of nodes and edges if they exist, nil if validation failed
//	     (e.g., nodes or edges do not exist or have an invalid ID).
func (g *OpenGraph) Len() int {
	return len(g.nodes) + len(g.edges)
}

// String returns a string representation of the graph after performing validation checks.
//
// It verifies that the nodes and edges exist in the graph,
// and that the nodes and edges have valid IDs. If any validation fails,
// the string representation is not returned.
//
// Arguments:
//
// Returns:
//
//	string: The string representation if it exists, nil if validation failed
//	        (e.g., nodes or edges do not exist or have an invalid ID).
func (g *OpenGraph) String() string {
	return fmt.Sprintf("OpenGraph(nodes=%d, edges=%d, source_kind='%s')",
		len(g.nodes), len(g.edges), g.sourceKind)
}

// Equal checks if two graphs are equal after performing validation checks.
//
// It verifies that the nodes and edges exist in the graph,
// and that the nodes and edges have valid IDs. If any validation fails,
// the graphs are not equal.
//
// Arguments:
//
// Returns:
//
//	bool: True if the graphs are equal, false if validation failed
//	     (e.g., nodes or edges do not exist or have an invalid ID).
func (g *OpenGraph) Equal(other *OpenGraph) bool {
	if g.GetNodeCount() != other.GetNodeCount() {
		return false
	}
	if g.GetEdgeCount() != other.GetEdgeCount() {
		return false
	}
	if g.GetSourceKind() != other.GetSourceKind() {
		return false
	}
	for _, node := range g.nodes {
		if !other.HasNode(node) {
			return false
		}
	}
	matched := make([]bool, len(other.edges))
	for _, e := range g.edges {
		found := false
		for i, candidate := range other.edges {
			if !matched[i] && (e == candidate || (e != nil && e.Equal(candidate))) {
				matched[i] = true
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
