package viz

import (
	"context"
	"fmt"
	"log"

	"github.com/aramani35/go-grad/core"
	"github.com/goccy/go-graphviz"
	"github.com/goccy/go-graphviz/cgraph"
)

type visit struct {
	value  *core.Value
	parent *cgraph.Node
}

func CreateExprGraph(val *core.Value) {
	ctx := context.Background()

	g, err := graphviz.New(ctx)
	if err != nil {
		log.Fatalf("Failed to initialize graphviz: %v", err)
	}
	defer g.Close()

	graph, err := g.Graph()
	if err != nil {
		log.Fatalf("Failed to create graph: %s", err)
	}
	defer graph.Close()

	g.SetLayout(graphviz.DOT)

	nodes := make(map[*core.Value]*graphviz.Node)
	var qu []visit

	qu = append(qu, visit{val, nil})

	for len(qu) != 0 {
		currentPair := qu[0]
		qu = qu[1:]

		nextParent := processValue(graph, nodes, currentPair.value, currentPair.parent)

		for child, _ := range currentPair.value.Children {
			qu = append(qu, visit{child, nextParent})
		}
	}

	graph_output_path := "expression_graph.png"
	err = g.RenderFilename(ctx, graph, graphviz.PNG, graph_output_path)

	if err != nil {
		log.Fatalf("Failed to render graph as PNG: %v", err)
	}

	log.Printf("Successfully generated graph image at: %s", graph_output_path)
}

func processValue(
	graph *graphviz.Graph,
	nodes map[*core.Value]*graphviz.Node,
	val *core.Value,
	parentNode *graphviz.Node,
) *graphviz.Node {
	valNode, ok := nodes[val]

	// Create node for value if DNE
	if !ok {
		nodeName := fmt.Sprintf("%s=%.5f, grad=%.5f", val.Label, val.Data, val.Grad)
		var err error
		valNode, err = graph.CreateNodeByName(nodeName)
		if err != nil {
			log.Fatalf("Failed to create node %v", err)
		}

		valNode.SetShape(cgraph.RectShape)
		valNode.SetLabel(nodeName)
		nodes[val] = valNode
	}

	if parentNode != nil {
		graph.CreateEdgeByName("", valNode, parentNode)
	}

	if val.Op != "" && len(val.Children) != 0 {
		opNode, err := graph.CreateNodeByName(fmt.Sprintf("%s-op-%p", val.Op, val))
		if err != nil {
			log.Fatalf("Failed to create node %v", err)
		}

		opNode.SetShape(cgraph.DiamondShape)
		opNode.SetLabel(val.Op)
		graph.CreateEdgeByName("", opNode, valNode)

		return opNode
	}

	return valNode
}
