package bpfsim

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os/exec"
	"strings"

	"github.com/dominikbraun/graph"
	"github.com/dominikbraun/graph/draw"
)

// Graph styling. The page around the graph is black and white; the one colour is
// the highlighter that marks the blocks this packet executed.
const (
	graphFont      = "Inconsolata,DejaVu Sans Mono,Menlo,monospace"
	inkColor       = "#000000"
	idleEdgeColor  = "#b8b8b8"
	idleNodeColor  = "#8c8c8c"
	highlightColor = "#ffe14a"
)

func GenerateSkeletonGraph(cOut *CaperOut) (graph.Graph[int, int], error) {
	g := graph.New(graph.IntHash, graph.Directed())
	for key, elem := range cOut.BpfBlocks {
		// A trailing \l left-aligns every line of the block, including the last.
		label := strings.Join(elem, "\\l") + "\\l"
		err := g.AddVertex(key, graph.VertexAttribute("shape", "box"), graph.VertexAttribute("label", label))
		if err != nil {
			return nil, err
		}
	}

	for key, elem := range cOut.SockFilters {
		if elem.jt == -1 && elem.jf == -1 {
			continue
		}
		err := g.AddEdge(key, elem.jt, idleEdge()...)
		if err != nil {
			return nil, err
		}

		err = g.AddEdge(key, elem.jf, idleEdge()...)
		if err != nil {
			return nil, err
		}
	}
	return g, nil
}

func idleEdge() []func(*graph.EdgeProperties) {
	return []func(*graph.EdgeProperties){
		graph.EdgeAttribute("color", idleEdgeColor),
		graph.EdgeAttribute("style", "dashed"),
		graph.EdgeAttribute("penwidth", "0.8"),
		graph.EdgeAttribute("arrowsize", "0.6"),
	}
}

// edgeToLabel names the branch the way BPF does (jt / jf) and shows the registers
// at the moment of the jump.
func edgeToLabel(edge Edge) string {
	branch := "jf"
	if edge.cond {
		branch = "jt"
	}
	return fmt.Sprintf(" %s  A=0x%X  X=0x%X ", branch, edge.aReg, edge.xReg)
}

func (bOut *bpfSimOut) GenerateBPFSimulationResult(idx int, skeletonGraph graph.Graph[int, int]) (*bpfSimOut, error) {
	new_graph, err := skeletonGraph.Clone()
	if err != nil {
		return nil, err
	}

	visited := map[int]bool{}
	for _, edge := range bOut.Edges {
		visited[edge.from], visited[edge.to] = true, true
		err = new_graph.UpdateEdge(
			edge.from,
			edge.to,
			graph.EdgeAttribute("label", edgeToLabel(edge)),
			graph.EdgeAttribute("style", "solid"),
			graph.EdgeAttribute("color", inkColor),
			graph.EdgeAttribute("penwidth", "2.2"),
			graph.EdgeAttribute("arrowsize", "0.8"))
		if err != nil {
			return nil, err
		}
	}
	if len(bOut.Edges) == 0 {
		visited[0] = true // the program returned from its first block
	}

	var dot bytes.Buffer
	if err := draw.DOT(new_graph, &dot); err != nil {
		return nil, err
	}

	// Highlight the executed blocks. DOT merges repeated node statements, so the
	// extra attributes are appended just before the graph's closing brace.
	src := dot.String()
	end := strings.LastIndex(src, "}")
	if end < 0 {
		return nil, fmt.Errorf("unexpected DOT output for packet %d", idx)
	}
	var marks strings.Builder
	for v := range visited {
		fmt.Fprintf(&marks, "\t%d [style=\"filled\", fillcolor=\"%s\", color=\"%s\", penwidth=\"1.4\"];\n", v, highlightColor, inkColor)
	}
	src = src[:end] + marks.String() + src[end:]

	cmd := exec.Command("dot", "-Tsvg",
		"-Gbgcolor=transparent", "-Gpad=0.15", "-Gnodesep=0.35", "-Granksep=0.45",
		"-Nfontname="+graphFont, "-Nfontsize=12", "-Nmargin=0.14,0.07",
		"-Ncolor="+idleNodeColor, "-Npenwidth=0.8", "-Nfontcolor="+inkColor,
		"-Efontname="+graphFont, "-Efontsize=10", "-Efontcolor="+inkColor)
	cmd.Stdin = strings.NewReader(src)
	svg, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	bOut.GraphSVG = base64.StdEncoding.EncodeToString(svg)
	return bOut, nil
}
