package gopengraph_test

import (
	"reflect"
	"strings"
	"testing"

	"encoding/json"

	"github.com/TheManticoreProject/gopengraph"
	"github.com/TheManticoreProject/gopengraph/edge"
	"github.com/TheManticoreProject/gopengraph/node"
	"github.com/TheManticoreProject/gopengraph/properties"
)

func TestExportJSON(t *testing.T) {
	t.Run("empty graph exports empty nodes and edges arrays", func(t *testing.T) {
		g := gopengraph.NewOpenGraph("test-source")
		jsonData, err := g.ExportJSON(true)
		if err != nil {
			t.Fatalf("ExportJSON failed: %v", err)
		}

		var result map[string]interface{}
		if err := json.Unmarshal([]byte(jsonData), &result); err != nil {
			t.Fatalf("Failed to unmarshal JSON: %v", err)
		}

		graphContent, ok := result["graph"].(map[string]interface{})
		if !ok {
			t.Fatalf("Expected 'graph' key in JSON output")
		}

		// Check for empty nodes array
		nodes, ok := graphContent["nodes"].([]interface{})
		if !ok {
			t.Fatalf("Expected 'nodes' key to be an array")
		}
		if len(nodes) != 0 {
			t.Errorf("Expected 'nodes' array to be empty, got %d elements", len(nodes))
		}

		// Check for empty edges array
		edges, ok := graphContent["edges"].([]interface{})
		if !ok {
			t.Fatalf("Expected 'edges' key to be an array")
		}
		if len(edges) != 0 {
			t.Errorf("Expected 'edges' array to be empty, got %d elements", len(edges))
		}
	})

	t.Run("metadata not present when includeMetadata is false", func(t *testing.T) {
		g := gopengraph.NewOpenGraph("test-source") // Ensure sourceKind is set for potential metadata
		jsonData, err := g.ExportJSON(false)
		if err != nil {
			t.Fatalf("ExportJSON failed: %v", err)
		}

		var result map[string]interface{}
		if err := json.Unmarshal([]byte(jsonData), &result); err != nil {
			t.Fatalf("Failed to unmarshal JSON: %v", err)
		}

		if _, exists := result["metadata"]; exists {
			t.Error("Expected 'metadata' key not to be present when includeMetadata is false")
		}
	})

	t.Run("metadata present when includeMetadata is true and sourceKind is set", func(t *testing.T) {
		g := gopengraph.NewOpenGraph("test-source")
		jsonData, err := g.ExportJSON(true)
		if err != nil {
			t.Fatalf("ExportJSON failed: %v", err)
		}

		var result map[string]interface{}
		if err := json.Unmarshal([]byte(jsonData), &result); err != nil {
			t.Fatalf("Failed to unmarshal JSON: %v", err)
		}

		metadata, ok := result["metadata"].(map[string]interface{})
		if !ok {
			t.Fatalf("Expected 'metadata' key to be present and a map when includeMetadata is true")
		}

		sourceKind, ok := metadata["source_kind"].(string)
		if !ok || sourceKind != "test-source" {
			t.Errorf("Expected 'source_kind' in metadata to be 'test-source', got %v", metadata["source_kind"])
		}
	})
}

func TestFromJSONPropertyMatching(t *testing.T) {
	jsonData := `{
  "graph": {
    "nodes": [
      { "id": "server-1", "kinds": ["Server"], "properties": { "name": "SRV1" } }
    ],
    "edges": [
      {
        "kind": "CustomRelationship",
        "start": {
          "match_by": "property",
          "property_matchers": [ { "key": "username", "operator": "equals", "value": "alice.smith" } ],
          "kind": "User"
        },
        "end": { "match_by": "id", "value": "server-1" }
      }
    ]
  }
}`

	g := gopengraph.NewOpenGraph("")
	if err := g.FromJSON(jsonData); err != nil {
		t.Fatalf("FromJSON failed: %v", err)
	}

	// The property-matched edge must be imported even though its start endpoint
	// does not correspond to a local node.
	if g.GetEdgeCount() != 1 {
		t.Fatalf("expected 1 edge, got %d", g.GetEdgeCount())
	}

	edges := g.GetEdgesByKind("CustomRelationship")
	if len(edges) != 1 {
		t.Fatalf("expected 1 CustomRelationship edge, got %d", len(edges))
	}
	start := edges[0].GetStart()
	if start.GetMatchBy() != edge.MatchByProperty {
		t.Errorf("expected start match_by %q, got %q", edge.MatchByProperty, start.GetMatchBy())
	}
	matchers := start.GetPropertyMatchers()
	if len(matchers) != 1 || matchers[0].Key != "username" || matchers[0].Value != "alice.smith" {
		t.Errorf("unexpected property matchers: %v", matchers)
	}

	// A graph holding only id-matched and property-matched endpoints must not
	// report the property endpoint as an orphan reference.
	for _, errMsg := range g.ValidateGraph() {
		if errMsg != "" && len(errMsg) >= 4 && errMsg[:4] == "Edge" {
			t.Errorf("unexpected orphan-edge validation error: %s", errMsg)
		}
	}
}

func TestNewOpenGraph(t *testing.T) {
	g := gopengraph.NewOpenGraph("test")
	if g == nil {
		t.Error("Expected non-nil OpenGraph")
	}
}

func TestAddNode(t *testing.T) {
	g := gopengraph.NewOpenGraph("test")
	n, err := node.NewNode("test-id", []string{"test-label"}, properties.NewProperties())
	if err != nil {
		t.Fatalf("Failed to create node: %v", err)
	}

	// Test adding new node
	if !g.AddNode(n) {
		t.Error("Expected AddNode to return true for new node")
	}

	// Test adding duplicate node
	if g.AddNode(n) {
		t.Error("Expected AddNode to return false for duplicate node")
	}
}

func TestFindPaths(t *testing.T) {
	g := gopengraph.NewOpenGraph("test")

	// Create test nodes
	n1, err := node.NewNode("1", []string{"node1"}, properties.NewProperties())
	if err != nil {
		t.Fatalf("Failed to create node: %v", err)
	}
	n2, err := node.NewNode("2", []string{"node2"}, properties.NewProperties())
	if err != nil {
		t.Fatalf("Failed to create node: %v", err)
	}
	n3, err := node.NewNode("3", []string{"node3"}, properties.NewProperties())
	if err != nil {
		t.Fatalf("Failed to create node: %v", err)
	}

	g.AddNode(n1)
	g.AddNode(n2)
	g.AddNode(n3)

	// Create edges
	e1, err := edge.NewEdge("1", "2", "CONNECTS_TO", properties.NewProperties())
	if err != nil {
		t.Fatalf("Failed to create edge: %v", err)
	}
	e2, err := edge.NewEdge("2", "3", "CONNECTS_TO", properties.NewProperties())
	if err != nil {
		t.Fatalf("Failed to create edge: %v", err)
	}

	g.AddEdge(e1)
	g.AddEdge(e2)

	// Test path finding
	paths := g.FindPaths("1", "3", 2)
	if len(paths) != 1 {
		t.Errorf("Expected 1 path, got %d", len(paths))
	}
	if len(paths[0]) != 3 {
		t.Errorf("Expected path length 3, got %d", len(paths[0]))
	}

	// Test non-existent path
	paths = g.FindPaths("1", "4", 2)
	if paths != nil {
		t.Error("Expected nil paths for non-existent node")
	}
}

func TestGetConnectedComponents(t *testing.T) {
	g := gopengraph.NewOpenGraph("test")

	// Create two separate components
	n1, err := node.NewNode("1", []string{"node1"}, properties.NewProperties())
	if err != nil {
		t.Fatalf("Failed to create node: %v", err)
	}
	n2, err := node.NewNode("2", []string{"node2"}, properties.NewProperties())
	if err != nil {
		t.Fatalf("Failed to create node: %v", err)
	}
	n3, err := node.NewNode("3", []string{"node3"}, properties.NewProperties())
	if err != nil {
		t.Fatalf("Failed to create node: %v", err)
	}
	n4, err := node.NewNode("4", []string{"node4"}, properties.NewProperties())
	if err != nil {
		t.Fatalf("Failed to create node: %v", err)
	}

	g.AddNode(n1)
	g.AddNode(n2)
	g.AddNode(n3)
	g.AddNode(n4)

	e1, err := edge.NewEdge("1", "2", "CONNECTS_TO", properties.NewProperties())
	if err != nil {
		t.Fatalf("Failed to create edge: %v", err)
	}
	e2, err := edge.NewEdge("3", "4", "CONNECTS_TO", properties.NewProperties())
	if err != nil {
		t.Fatalf("Failed to create edge: %v", err)
	}

	g.AddEdge(e1)
	g.AddEdge(e2)

	components := g.GetConnectedComponents()
	if len(components) != 2 {
		t.Errorf("Expected 2 components, got %d", len(components))
	}

	// Check component sizes
	for _, comp := range components {
		if len(comp) != 2 {
			t.Errorf("Expected component size 2, got %d", len(comp))
		}
	}
}

func TestJSONioInvolution(t *testing.T) {
	// Create an OpenGraph instance
	graph := gopengraph.NewOpenGraph("Base")

	// Create nodes
	bobProps := properties.NewProperties()
	bobProps.SetProperty("displayname", "bob")
	bobProps.SetProperty("property", "a")
	bobProps.SetProperty("objectid", "123")
	bobProps.SetProperty("name", "BOB")

	bobNode, _ := node.NewNode("123", []string{"Person", "Base"}, bobProps)

	aliceProps := properties.NewProperties()
	aliceProps.SetProperty("displayname", "alice")
	aliceProps.SetProperty("property", "b")
	aliceProps.SetProperty("objectid", "234")
	aliceProps.SetProperty("name", "ALICE")

	aliceNode, _ := node.NewNode("234", []string{"Person", "Base"}, aliceProps)

	// Add nodes to graph
	graph.AddNode(bobNode)
	graph.AddNode(aliceNode)

	// Create edge: Bob knows Alice
	knowsEdge, _ := edge.NewEdge(
		bobNode.GetID(),   // Bob is the start
		aliceNode.GetID(), // Alice is the end
		"Knows",
		nil,
	)

	// Add edge to graph
	graph.AddEdge(knowsEdge)

	// ============================

	// Export to JSON
	jsonData, err := graph.ExportJSON(true)
	if err != nil {
		t.Fatalf("ExportJSON failed: %v", err)
	}

	importedGraph := gopengraph.NewOpenGraph("")
	// Import from JSON
	err = importedGraph.FromJSON(jsonData)
	if err != nil {
		t.Fatalf("FromJSON failed: %v", err)
	}

	// Check that the graph is the same
	if importedGraph.GetNodeCount() != graph.GetNodeCount() {
		t.Errorf("Expected %d nodes, got %d", graph.GetNodeCount(), importedGraph.GetNodeCount())
	}
	if importedGraph.GetEdgeCount() != graph.GetEdgeCount() {
		t.Errorf("Expected %d edges, got %d", graph.GetEdgeCount(), importedGraph.GetEdgeCount())
	}
	if importedGraph.GetSourceKind() != graph.GetSourceKind() {
		t.Errorf("Expected source kind '%s', got %s", graph.GetSourceKind(), importedGraph.GetSourceKind())
	}
	if !importedGraph.Equal(graph) {
		t.Errorf("Expected graphs to be equal")
	}
}

func TestFindPathsThroughSharedNode(t *testing.T) {
	g := gopengraph.NewOpenGraph("")
	for _, id := range []string{"S", "A", "B", "C", "T"} {
		n, err := node.NewNode(id, nil, nil)
		if err != nil || !g.AddNode(n) {
			t.Fatalf("add node %s: %v", id, err)
		}
	}
	for _, pair := range [][2]string{{"S", "A"}, {"S", "B"}, {"A", "C"}, {"B", "C"}, {"C", "T"}, {"C", "A"}} {
		e, err := edge.NewEdge(pair[0], pair[1], "Links", nil)
		if err != nil || !g.AddEdge(e) {
			t.Fatalf("add edge %v: %v", pair, err)
		}
	}
	parallel, err := edge.NewEdge("C", "T", "Connects", nil)
	if err != nil || !g.AddEdge(parallel) {
		t.Fatalf("add parallel edge: %v", err)
	}

	want := [][]string{{"S", "A", "C", "T"}, {"S", "B", "C", "T"}}
	if got := g.FindPaths("S", "T", 5); !reflect.DeepEqual(got, want) {
		t.Errorf("FindPaths with cycle and parallel edges = %v, want %v", got, want)
	}
	if got := g.FindPaths("S", "T", 3); !reflect.DeepEqual(got, want) {
		t.Errorf("FindPaths at exact depth = %v, want %v", got, want)
	}
	if got := g.FindPaths("S", "T", 2); len(got) != 0 {
		t.Errorf("FindPaths above depth limit = %v, want no paths", got)
	}
}

func TestLocalGraphOperationsRespectEndpointStrategies(t *testing.T) {
	g := gopengraph.NewOpenGraph("")
	for _, id := range []string{"A", "B"} {
		n, err := node.NewNode(id, nil, nil)
		if err != nil || !g.AddNode(n) {
			t.Fatalf("add node %s: %v", id, err)
		}
	}
	idA := edge.NewEndpointByID("A")
	nameB := edge.NewEndpointByName("B", "")
	property := edge.NewEndpointByProperty([]edge.PropertyMatcher{{Key: "name", Operator: "equals", Value: "B"}}, "")
	external := edge.NewEndpointByID("external")
	for _, pair := range [][2]edge.Endpoint{{idA, nameB}, {nameB, idA}, {idA, property}, {property, idA}, {idA, external}, {external, idA}} {
		e, err := edge.NewEdgeWithEndpoints(pair[0], pair[1], "Links", nil)
		if err != nil {
			t.Fatal(err)
		}
		g.AddEdgeWithoutValidation(e)
	}

	if from, to := g.GetEdgesFromNode("B"), g.GetEdgesToNode("B"); len(from) != 0 || len(to) != 0 {
		t.Errorf("name was treated as a local ID: from=%v to=%v", from, to)
	}
	if len(g.GetEdgesFromNode("A")) != 3 || len(g.GetEdgesToNode("A")) != 3 {
		t.Error("adjacency should still include direct ID references to A")
	}
	if paths := g.FindPaths("A", "B", 3); len(paths) != 0 {
		t.Errorf("unexpected path through unresolved endpoints: %v", paths)
	}
	components := g.GetConnectedComponents()
	if len(components) != 2 || len(components[0]) != 1 || len(components[1]) != 1 {
		t.Errorf("expected exactly two singleton components: %v", components)
	}
	if !g.RemoveNodeByID("B") || g.GetEdgeCount() != 6 {
		t.Errorf("removing B changed edges that do not reference it by ID: %d edges remain", g.GetEdgeCount())
	}
	if !g.RemoveNodeByID("A") || g.GetEdgeCount() != 0 {
		t.Errorf("removing A left ID-matched edges: %d edges remain", g.GetEdgeCount())
	}
}

func TestFromJSONRequiresGraphArrays(t *testing.T) {
	for _, tc := range []struct {
		payload string
		field   string
	}{
		{`{}`, "graph.nodes"},
		{`null`, "graph.nodes"},
		{`{"graph":null}`, "graph.nodes"},
		{`{"graph":{"nodes":null,"edges":[]}}`, "graph.nodes"},
		{`{"graph":{"edges":[]}}`, "graph.nodes"},
		{`{"graph":{"nodes":[]}}`, "graph.edges"},
		{`{"graph":{"nodes":[],"edges":null}}`, "graph.edges"},
		{`{"graph":{"nodes":[{"id":"A"}],"edges":[]}}`, "graph.nodes[0].kinds"},
		{`{"graph":{"nodes":[{"id":"A","kinds":null}],"edges":[]}}`, "graph.nodes[0].kinds"},
	} {
		g := gopengraph.NewOpenGraph("")
		if err := g.FromJSON(tc.payload); err == nil || !strings.Contains(err.Error(), tc.field) {
			t.Errorf("FromJSON(%s) = %v, want an error for %s", tc.payload, err, tc.field)
		}
	}

	g := gopengraph.NewOpenGraph("")
	for _, payload := range []string{`{"graph":{"nodes":[],"edges":[]}}`, `{"graph":{"nodes":[{"id":"A","kinds":[]}],"edges":[]}}`} {
		if err := g.FromJSON(payload); err != nil {
			t.Errorf("FromJSON(%s) rejected explicit empty arrays: %v", payload, err)
		}
	}
}

func TestFromJSONInvalidPropertyReturnsError(t *testing.T) {
	for _, tc := range []struct {
		payload string
		record  string
	}{
		{`{"graph":{"nodes":[{"id":"A","kinds":[],"properties":{"bad":null}}],"edges":[]}}`, "graph.nodes[0] (node \"A\")"},
		{`{"graph":{"nodes":[{"id":"A","kinds":[]}],"edges":[{"kind":"Links","start":{"value":"A"},"end":{"value":"A"}},{"kind":"Links","start":{"value":"A"},"end":{"value":"A"},"properties":{"bad":[1,"two"]}}]}}`, "graph.edges[1] (edge of kind \"Links\")"},
	} {
		g := gopengraph.NewOpenGraph("")
		err := g.FromJSON(tc.payload)
		if err == nil || !strings.Contains(err.Error(), tc.record) || !strings.Contains(err.Error(), `"bad"`) {
			t.Errorf("FromJSON(%s) = %v, want an error naming the record and property", tc.payload, err)
		}
	}
}

func TestFromJSONLeavesGraphUnchangedOnFailure(t *testing.T) {
	g := gopengraph.NewOpenGraph("")
	existing, err := node.NewNode("existing", nil, nil)
	if err != nil || !g.AddNode(existing) {
		t.Fatalf("add existing node: %v", err)
	}
	existingEdge, err := edge.NewEdge("existing", "existing", "Links", nil)
	if err != nil || !g.AddEdge(existingEdge) {
		t.Fatalf("add existing edge: %v", err)
	}

	for _, payload := range []string{
		`{"metadata":{"source_kind":"Imported"},"graph":{"nodes":[{"id":"A","kinds":[]},{"id":"","kinds":[]}],"edges":[]}}`,
		`{"metadata":{"source_kind":"Imported"},"graph":{"nodes":[{"id":"A","kinds":[]}],"edges":[{"kind":"Links","start":{"value":"A"},"end":{"value":"existing"}},{"kind":"!","start":{"value":"A"},"end":{"value":"existing"}}]}}`,
	} {
		if err := g.FromJSON(payload); err == nil {
			t.Fatalf("FromJSON(%s) succeeded unexpectedly", payload)
		}
		if g.GetSourceKind() != "" || g.GetNodeCount() != 1 || g.GetNode("existing") != existing ||
			len(existing.GetKinds()) != 0 || g.GetEdgeCount() != 1 || !g.HasEdge(existingEdge) {
			t.Fatalf("graph changed after rejecting %s", payload)
		}
	}

	const valid = `{"metadata":{"source_kind":"Imported"},"graph":{"nodes":[{"id":"A","kinds":[]}],"edges":[{"kind":"Links","start":{"value":"A"},"end":{"value":"existing"}}]}}`
	if err := g.FromJSON(valid); err != nil || g.GetSourceKind() != "Imported" || g.GetEdgeCount() != 2 || !g.GetNode("A").HasKind("Imported") {
		t.Fatalf("successful retry did not commit the staged changes: %v", err)
	}
}

func TestFromJSONPreservesExternalIDEdges(t *testing.T) {
	const payload = `{"graph":{"nodes":[],"edges":[{"kind":"Links","start":{"value":"A"},"end":{"value":"B"}}]}}`
	g := gopengraph.NewOpenGraph("")
	for i := 0; i < 2; i++ {
		if err := g.FromJSON(payload); err != nil {
			t.Fatal(err)
		}
	}
	e, err := edge.NewEdge("A", "B", "Links", nil)
	if err != nil {
		t.Fatal(err)
	}
	if g.GetNodeCount() != 0 || g.GetEdgeCount() != 1 || !g.HasEdge(e) {
		t.Fatalf("edge-only import = %v, want exactly one A-to-B edge", g)
	}

	exported, err := g.ExportJSON(false)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip := gopengraph.NewOpenGraph("")
	if err := roundTrip.FromJSON(exported); err != nil || !roundTrip.Equal(g) {
		t.Fatalf("edge-only export did not round-trip: %v", err)
	}
}

func TestFromJSONRejectsConflictingEndpointFields(t *testing.T) {
	for _, tc := range []struct {
		endpoint string
		field    string
		strategy string
	}{
		{`{"match_by":"property","value":"ignored","property_matchers":[{"key":"label","operator":"equals","value":"A"}]}`, "value", "property"},
		{`{"match_by":"property","value":null,"property_matchers":[{"key":"label","operator":"equals","value":"A"}]}`, "value", "property"},
		{`{"value":"A","property_matchers":[]}`, "property_matchers", "id"},
		{`{"match_by":"id","value":"A","property_matchers":null}`, "property_matchers", "id"},
		{`{"match_by":"name","value":"A","property_matchers":[]}`, "property_matchers", "name"},
	} {
		payload := `{"graph":{"nodes":[],"edges":[{"kind":"Links","start":` + tc.endpoint + `,"end":{"value":"B"}}]}}`
		err := gopengraph.NewOpenGraph("").FromJSON(payload)
		if err == nil || !strings.Contains(err.Error(), tc.field+` is forbidden with match_by "`+tc.strategy+`"`) {
			t.Errorf("FromJSON with endpoint %s = %v, want an error naming the conflict", tc.endpoint, err)
		}
	}
}

func TestFromJSONPreservesIDEndpointKindFilters(t *testing.T) {
	const payload = `{"graph":{"nodes":[],"edges":[
		{"kind":"Links","start":{"value":"A","kind":"Asset"},"end":{"match_by":"id","value":"B","kind":"Item"}},
		{"kind":"Links","start":{"value":"A","kind":"Other"},"end":{"match_by":"id","value":"B","kind":"Item"}}
	]}}`
	g := gopengraph.NewOpenGraph("")
	if err := g.FromJSON(payload); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Asset", "Other"} {
		e, err := edge.NewEdgeWithEndpoints(edge.NewEndpointByIDWithKind("A", want), edge.NewEndpointByIDWithKind("B", "Item"), "Links", nil)
		if err != nil || !g.HasEdge(e) {
			t.Fatalf("edge with kind filter %q missing: %v", want, err)
		}
	}
	exported, err := g.ExportJSON(false)
	if err != nil {
		t.Fatal(err)
	}
	second := gopengraph.NewOpenGraph("")
	if err := second.FromJSON(exported); err != nil || second.GetEdgeCount() != 2 || !second.Equal(g) {
		t.Fatalf("filters did not round-trip: %v", err)
	}
}

func TestNumericPropertyMatcherSurvivesJSONRoundTrip(t *testing.T) {
	g := gopengraph.NewOpenGraph("")
	end := edge.NewEndpointByProperty([]edge.PropertyMatcher{{Key: "count", Operator: "equals", Value: 7}}, "")
	e, err := edge.NewEdgeWithEndpoints(edge.NewEndpointByID("A"), end, "Links", nil)
	if err != nil {
		t.Fatal(err)
	}
	g.AddEdgeWithoutValidation(e)
	data, err := g.ExportJSON(false)
	if err != nil {
		t.Fatal(err)
	}
	imported := gopengraph.NewOpenGraph("")
	if err := imported.FromJSON(data); err != nil {
		t.Fatal(err)
	}
	if !imported.HasEdge(e) || !g.Equal(imported) || !imported.Equal(g) {
		t.Fatal("numeric matcher changed edge identity after JSON round trip")
	}
}

func TestFromJSONPreservesLargeNumbers(t *testing.T) {
	const payload = `{"graph":{"nodes":[{"id":"A","kinds":[],"properties":{"n":9007199254740993,"numbers":[1,9007199254740993,0.5]}}],
		"edges":[{"kind":"Links","start":{"value":"A"},"end":{"match_by":"property","property_matchers":[{"key":"n","operator":"equals","value":-9007199254740993}]},
			"properties":{"n":18446744073709551617}}]}}`
	g := gopengraph.NewOpenGraph("")
	if err := g.FromJSON(payload + " \n\t\r"); err != nil {
		t.Fatal(err)
	}
	n := g.GetNode("A")
	if got := n.GetProperty("n"); got != json.Number("9007199254740993") {
		t.Errorf("node property = %v (%T)", got, got)
	}
	if got, want := n.GetProperty("numbers"), []interface{}{json.Number("1"), json.Number("9007199254740993"), json.Number("0.5")}; !reflect.DeepEqual(got, want) {
		t.Errorf("numeric array = %v, want %v", got, want)
	}
	e := g.GetEdgesByKind("Links")[0]
	if got := e.GetProperty("n"); got != json.Number("18446744073709551617") {
		t.Errorf("edge property = %v (%T)", got, got)
	}
	if got := e.GetEnd().GetPropertyMatchers()[0].Value; got != json.Number("-9007199254740993") {
		t.Errorf("matcher value = %v (%T)", got, got)
	}
	data, err := g.ExportJSON(false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(data, `"n": 9007199254740993`) ||
		!strings.Contains(data, `"n": 18446744073709551617`) ||
		!strings.Contains(data, `"value": -9007199254740993`) {
		t.Errorf("export lost numeric precision: %s", data)
	}
	for _, suffix := range []string{" {}", " trailing", "\u00A0"} {
		if err := g.FromJSON(payload + suffix); err == nil {
			t.Errorf("accepted trailing data %q", suffix)
		}
	}
}

func TestExportJSONKeepsSequencePropertiesAsArrays(t *testing.T) {
	type octet uint8
	type octets []octet
	g := gopengraph.NewOpenGraph("")
	props := properties.NewPropertiesFromMap(map[string]interface{}{
		"bytes": []byte{1, 2}, "namedBytes": octets{3, 255},
		"nilInts": []int(nil), "emptyBytes": []byte{},
	})
	n, err := node.NewNode("A", nil, props)
	if err != nil || !g.AddNode(n) {
		t.Fatalf("add node: %v", err)
	}
	e, err := edge.NewEdge("A", "A", "Links", props)
	if err != nil || !g.AddEdge(e) {
		t.Fatalf("add edge: %v", err)
	}

	data, err := g.ExportJSON(false)
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Graph struct {
			Nodes []struct{ Properties map[string][]int }
			Edges []struct{ Properties map[string][]int }
		}
	}
	if err := json.Unmarshal([]byte(data), &document); err != nil {
		t.Fatal(err)
	}
	want := map[string][]int{"bytes": {1, 2}, "namedBytes": {3, 255}, "nilInts": {}, "emptyBytes": {}}
	for _, got := range []map[string][]int{document.Graph.Nodes[0].Properties, document.Graph.Edges[0].Properties} {
		if !reflect.DeepEqual(got, want) {
			t.Errorf("exported properties = %v, want %v", got, want)
		}
	}
	if got := props.GetProperty("bytes"); !reflect.DeepEqual(got, []byte{1, 2}) {
		t.Errorf("stored bytes changed during export: %v (%T)", got, got)
	}
}

func TestGraphEqualCountsDuplicateEdgesIndividually(t *testing.T) {
	makeGraph := func(kinds ...string) *gopengraph.OpenGraph {
		t.Helper()
		g := gopengraph.NewOpenGraph("")
		for _, kind := range kinds {
			e, err := edge.NewEdge("A", "B", kind, nil)
			if err != nil {
				t.Fatal(err)
			}
			g.AddEdgeWithoutValidation(e)
		}
		return g
	}
	left := makeGraph("Links", "Links", "Connects")
	right := makeGraph("Links", "Connects", "Connects")
	if left.Equal(right) || right.Equal(left) {
		t.Fatal("graphs with distinct edge multiplicities compared equal")
	}
	equivalent := makeGraph("Links", "Connects", "Links")
	if !left.Equal(equivalent) || !equivalent.Equal(left) {
		t.Fatal("identical edge multisets with different order compared unequal")
	}
}

func TestAddNodeRejectsNilAndUninitializedNodes(t *testing.T) {
	g := gopengraph.NewOpenGraph("Source")
	for _, n := range []*node.Node{nil, {}} {
		if g.AddNode(n) {
			t.Errorf("AddNode accepted invalid node of type %T", n)
		}
	}
	if g.GetNodeCount() != 0 {
		t.Errorf("invalid insertions changed node count to %d", g.GetNodeCount())
	}
	if _, err := g.ExportJSON(false); err != nil {
		t.Fatalf("graph no longer exports: %v", err)
	}
}

func TestAddEdgeDeduplicatesReorderedPropertyMatchers(t *testing.T) {
	g := gopengraph.NewOpenGraph("")
	n, err := node.NewNode("A", nil, nil)
	if err != nil || !g.AddNode(n) {
		t.Fatalf("add node: %v", err)
	}
	label := edge.PropertyMatcher{Key: "label", Operator: "equals", Value: "Book"}
	active := edge.PropertyMatcher{Key: "active", Operator: "equals", Value: true}
	makeEdge := func(matchers ...edge.PropertyMatcher) *edge.Edge {
		t.Helper()
		e, err := edge.NewEdgeWithEndpoints(edge.NewEndpointByID("A"), edge.NewEndpointByProperty(matchers, ""), "Links", nil)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	if !g.AddEdge(makeEdge(label, active)) || g.AddEdge(makeEdge(active, label)) {
		t.Fatal("reordering matching criteria changed edge identity")
	}
	if !g.AddEdge(makeEdge(label, label)) {
		t.Fatal("different matching criteria were treated as a duplicate")
	}
}

func TestGraphRejectsReservedSourceKindAtJSONBoundary(t *testing.T) {
	g := gopengraph.NewOpenGraph("Tag_Source")
	n, err := node.NewNode("A", []string{"Asset"}, nil)
	if err != nil || !g.AddNode(n) {
		t.Fatalf("add node: %v", err)
	}
	if n.HasKind("Tag_Source") {
		t.Fatal("reserved source kind added as a node kind")
	}
	if _, err := g.ExportJSON(true); err == nil {
		t.Fatal("export included a reserved source kind")
	}
	if _, err := g.ExportJSON(false); err != nil {
		t.Fatalf("export without metadata failed: %v", err)
	}

	imported := gopengraph.NewOpenGraph("")
	const payload = `{"metadata":{"source_kind":"TAG_Source"},"graph":{"nodes":[],"edges":[]}}`
	if err := imported.FromJSON(payload); err == nil {
		t.Fatal("import accepted a reserved source kind")
	}
}

func TestNodeIDRejectsColons(t *testing.T) {
	const id = "asset:123"
	if _, err := node.NewNode(id, nil, nil); err == nil || !strings.Contains(err.Error(), "colon") {
		t.Errorf("NewNode(%q) = %v, want a colon error", id, err)
	}
	const payload = `{"graph":{"nodes":[{"id":"asset:123","kinds":[]}],"edges":[]}}`
	g := gopengraph.NewOpenGraph("")
	if err := g.FromJSON(payload); err == nil || !strings.Contains(err.Error(), id) || !strings.Contains(err.Error(), "colon") {
		t.Errorf("FromJSON = %v, want a colon error identifying %q", err, id)
	}
	if g.GetNodeCount() != 0 {
		t.Error("invalid node ID changed the graph")
	}
}

func TestFromJSONValidatesMetadata(t *testing.T) {
	const graph = `"graph":{"nodes":[],"edges":[]}`
	for _, tc := range []struct {
		metadata, want string
	}{
		{`null`, "metadata must be an object"},
		{`[]`, "metadata must be an object"},
		{`"Source"`, "metadata must be an object"},
		{`{"source_kind":"Demo","other":true}`, `unsupported metadata field "other"`},
		{`{"Source_Kind":"Demo"}`, `unsupported metadata field "Source_Kind"`},
		{`{"source_kind":12}`, "invalid metadata.source_kind"},
	} {
		g := gopengraph.NewOpenGraph("")
		err := g.FromJSON(`{"metadata":` + tc.metadata + `,` + graph + `}`)
		if err == nil || !strings.Contains(err.Error(), tc.want) || g.GetSourceKind() != "" {
			t.Errorf("metadata %s: got %v and source kind %q, want %q and no source kind", tc.metadata, err, g.GetSourceKind(), tc.want)
		}
	}

	g := gopengraph.NewOpenGraph("")
	for _, payload := range []string{`{` + graph + `}`, `{"metadata":{},` + graph + `}`, `{"metadata":{"source_kind":null},` + graph + `}`} {
		if err := g.FromJSON(payload); err != nil || g.GetSourceKind() != "" {
			t.Errorf("valid empty metadata %s gave %v and source kind %q", payload, err, g.GetSourceKind())
		}
	}
	if err := g.FromJSON(`{"metadata":{"source_kind":"Demo"},` + graph + `}`); err != nil || g.GetSourceKind() != "Demo" {
		t.Errorf("valid source kind not adopted: %v", err)
	}
	if err := g.FromJSON(`{"metadata":{"source_kind":"Other"},` + graph + `}`); err != nil || g.GetSourceKind() != "Demo" {
		t.Errorf("existing source kind not preserved: %v", err)
	}
}
