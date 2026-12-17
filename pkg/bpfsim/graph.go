package bpfsim

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

// The control-flow graph is laid out once per program and every packet is drawn
// on that same layout, so blocks and arrows stay put while you step through
// packets; only the marking changes.
//
// Graphviz does the layout (`dot -Tjson`) and the SVG is written here from the
// geometry it returns. Nothing a packet adds may change that geometry, so the
// registers at each jump are not edge labels (which dot lays out): they are a
// small tag drawn afterwards under the block that jumped, beside the arrow it
// took, in the gap dot leaves between rows.

// Graph styling. The page around the graph is black and white; the one colour is
// the highlighter that marks the blocks this packet executed.
const (
	graphFont      = "Inconsolata,DejaVu Sans Mono,Menlo,monospace"
	svgFont        = "Inconsolata, 'DejaVu Sans Mono', Menlo, monospace"
	inkColor       = "#000000"
	idleEdgeColor  = "#b8b8b8"
	idleNodeColor  = "#8c8c8c"
	highlightColor = "#ffe14a"
	graphPad       = 11.0 // points of margin around the drawing
	tagSize        = 10.0 // font size of the register tags
	tagCharWidth   = 0.6  // monospace advance, in font sizes, to keep tags on the canvas
)

// jumpTag names the branch a block took and the registers when it took it.
func jumpTag(e Edge) string {
	branch := "jf"
	if e.cond {
		branch = "jt"
	}
	return fmt.Sprintf("%s  A=0x%X  X=0x%X", branch, e.aReg, e.xReg)
}

type point struct{ x, y float64 }

// textLine is one line of text as Graphviz placed it: at is the baseline start
// for left-aligned text, the baseline centre for centred text.
type textLine struct {
	at     point
	anchor string
	size   float64
	text   string
}

type layoutNode struct {
	id   int
	box  []point
	text []textLine
}

// branch identifies an edge by the block it leaves and the way it leaves.
// Keying on the target instead would conflate jt and jf when both go to the
// same block.
type branch struct {
	from int
	cond bool
}

type layoutEdge struct {
	branch
	curve []point // cubic Bézier: start, then three points per segment
	arrow []point // arrowhead polygon
}

type graphLayout struct {
	width, height float64
	nodes         []layoutNode
	edges         []layoutEdge
}

// programDOT describes the program to Graphviz with blocks and edges in a fixed
// order (blocks by label, jt before jf), so the same program always gets the
// same layout; ordering=out keeps jt on the left of jf.
func programDOT(cOut *CaperOut) (string, map[string]branch) {
	keys := make([]int, 0, len(cOut.BpfBlocks))
	for k := range cOut.BpfBlocks {
		keys = append(keys, k)
	}
	sort.Ints(keys)

	var b strings.Builder
	b.WriteString("digraph bpf {\n")
	b.WriteString("\tordering=out; nodesep=0.35; ranksep=0.45;\n")
	fmt.Fprintf(&b, "\tnode [shape=box, fontname=%q, fontsize=12, margin=\"0.14,0.07\"];\n", graphFont)
	b.WriteString("\tedge [arrowsize=0.7];\n")

	ids := map[string]branch{}
	var edges strings.Builder
	for _, k := range keys {
		lines := make([]string, 0, len(cOut.BpfBlocks[k])+1)
		for _, l := range cOut.BpfBlocks[k] {
			lines = append(lines, dotEscape(l))
		}
		if sf, ok := cOut.SockFilters[k]; ok && (sf.jt != -1 || sf.jf != -1) {
			for _, e := range []struct {
				to   int
				cond bool
				name string
			}{{sf.jt, true, "jt"}, {sf.jf, false, "jf"}} {
				id := fmt.Sprintf("%d-%s", k, e.name)
				ids[id] = branch{from: k, cond: e.cond}
				fmt.Fprintf(&edges, "\t%d -> %d [id=%q];\n", k, e.to, id)
			}
		}
		// A trailing \l left-aligns every line of the block, including the last.
		fmt.Fprintf(&b, "\t%d [label=\"%s\\l\"];\n", k, strings.Join(lines, `\l`))
	}
	b.WriteString(edges.String())
	b.WriteString("}\n")
	return b.String(), ids
}

func dotEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}

// The parts of Graphviz's JSON output used here. The _draw_ family holds xdot
// drawing operations in Graphviz coordinates (origin bottom-left, in points).
type xdotOp struct {
	Op     string       `json:"op"`
	Points [][2]float64 `json:"points"`
	Pt     [2]float64   `json:"pt"`
	Align  string       `json:"align"`
	Size   float64      `json:"size"`
	Text   string       `json:"text"`
}

type dotJSON struct {
	BB      string `json:"bb"`
	Objects []struct {
		Name  string   `json:"name"`
		Draw  []xdotOp `json:"_draw_"`
		LDraw []xdotOp `json:"_ldraw_"`
	} `json:"objects"`
	Edges []struct {
		ID    string   `json:"id"`
		Draw  []xdotOp `json:"_draw_"`
		HDraw []xdotOp `json:"_hdraw_"`
	} `json:"edges"`
}

// layoutProgram runs Graphviz once for the program and keeps the geometry, with
// y flipped so it can be written straight into SVG.
func layoutProgram(cOut *CaperOut) (*graphLayout, error) {
	src, ids := programDOT(cOut)
	cmd := exec.Command("dot", "-Tjson")
	cmd.Stdin = strings.NewReader(src)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("dot: %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	var g dotJSON
	if err := json.Unmarshal(out, &g); err != nil {
		return nil, fmt.Errorf("reading dot output: %w", err)
	}
	var x0, y0, x1, y1 float64
	if _, err := fmt.Sscanf(g.BB, "%g,%g,%g,%g", &x0, &y0, &x1, &y1); err != nil {
		return nil, fmt.Errorf("reading dot bounding box %q: %w", g.BB, err)
	}

	l := &graphLayout{width: x1 - x0 + 2*graphPad, height: y1 - y0 + 2*graphPad}
	at := func(p [2]float64) point { return point{p[0] - x0 + graphPad, y1 - p[1] + graphPad} }
	points := func(ops []xdotOp) []point {
		for _, op := range ops {
			switch op.Op {
			case "b", "B", "p", "P": // Bézier or polygon, outlined or filled
				ps := make([]point, len(op.Points))
				for i, p := range op.Points {
					ps[i] = at(p)
				}
				return ps
			}
		}
		return nil
	}
	text := func(ops []xdotOp) []textLine {
		var lines []textLine
		size := 0.0
		for _, op := range ops {
			switch op.Op {
			case "F":
				size = op.Size
			case "T":
				anchor := map[string]string{"l": "start", "r": "end"}[op.Align]
				if anchor == "" {
					anchor = "middle"
				}
				lines = append(lines, textLine{at: at(op.Pt), anchor: anchor, size: size, text: op.Text})
			}
		}
		return lines
	}

	for _, o := range g.Objects {
		id, err := strconv.Atoi(o.Name)
		if err != nil {
			continue // not a block
		}
		l.nodes = append(l.nodes, layoutNode{id: id, box: points(o.Draw), text: text(o.LDraw)})
	}
	for _, e := range g.Edges {
		br, ok := ids[e.ID]
		if !ok {
			return nil, fmt.Errorf("dot returned an unknown edge %q", e.ID)
		}
		l.edges = append(l.edges, layoutEdge{branch: br, curve: points(e.Draw), arrow: points(e.HDraw)})
	}
	sort.Slice(l.nodes, func(a, b int) bool { return l.nodes[a].id < l.nodes[b].id })
	sort.Slice(l.edges, func(a, b int) bool {
		ea, eb := l.edges[a], l.edges[b]
		return ea.from < eb.from || (ea.from == eb.from && ea.cond && !eb.cond)
	})
	return l, nil
}

// render draws the program with the path one packet took marked: the blocks it
// ran, the jumps it made and the registers at each jump.
func (l *graphLayout) render(path []Edge) []byte {
	taken := map[branch]bool{}
	jumped := map[int]Edge{}         // the jump each executed block made
	visited := map[int]bool{0: true} // every packet runs the first block
	for _, e := range path {
		taken[branch{e.from, e.cond}] = true
		jumped[e.from] = e
		visited[e.from], visited[e.to] = true, true
	}

	var b bytes.Buffer
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.2fpt" height="%.2fpt" viewBox="0 0 %.2f %.2f">`+"\n",
		l.width, l.height, l.width, l.height)
	fmt.Fprintf(&b, `<g font-family="%s" fill="%s">`+"\n", svgFont, inkColor)

	// Idle edges first, then blocks, then the path on top so nothing hides it.
	for _, e := range l.edges {
		if !taken[e.branch] {
			writeEdge(&b, e, idleEdgeColor, 0.8, true)
		}
	}
	nodes := map[int]layoutNode{}
	for _, n := range l.nodes {
		nodes[n.id] = n
		if visited[n.id] {
			fmt.Fprintf(&b, `<polygon points="%s" fill="%s" stroke="%s" stroke-width="1.4"/>`+"\n", svgPoints(n.box), highlightColor, inkColor)
		} else {
			fmt.Fprintf(&b, `<polygon points="%s" fill="none" stroke="%s" stroke-width="0.8"/>`+"\n", svgPoints(n.box), idleNodeColor)
		}
		for _, t := range n.text {
			writeText(&b, t, t.text)
		}
	}
	for _, e := range l.edges {
		if taken[e.branch] {
			writeEdge(&b, e, inkColor, 2.2, false)
		}
	}
	for _, e := range l.edges {
		if taken[e.branch] {
			l.writeTag(&b, nodes[e.from], e, jumpTag(jumped[e.from]))
		}
	}

	b.WriteString("</g>\n</svg>\n")
	return b.Bytes()
}

// writeTag puts a jump's tag just under the block, on the side of the arrow it
// leaves by that the arrow is not heading to, so the two do not cross. It is
// haloed in white because a longer edge may pass behind it.
func (l *graphLayout) writeTag(b *bytes.Buffer, n layoutNode, e layoutEdge, s string) {
	if len(n.box) == 0 || len(e.curve) == 0 {
		return
	}
	_, bottom := boxRange(n.box, func(p point) float64 { return p.y })
	start, end := e.curve[0], e.curve[len(e.curve)-1]
	width := float64(len(s)) * tagSize * tagCharWidth
	const gap = 5.0
	x := start.x + gap // left edge of the text
	if end.x > start.x {
		x = start.x - gap - width
	}
	x = max(graphPad/2, min(x, l.width-graphPad/2-width))
	fmt.Fprintf(b, `<text x="%.2f" y="%.2f" font-size="%g" stroke="#ffffff" stroke-width="3" stroke-linejoin="round" paint-order="stroke" xml:space="preserve">%s</text>`+"\n",
		x, bottom+tagSize+2, tagSize, html.EscapeString(s))
}

// writeEdge draws an edge and its arrowhead.
func writeEdge(b *bytes.Buffer, e layoutEdge, color string, width float64, dashed bool) {
	if len(e.curve) > 0 {
		b.WriteString(`<path d="M`)
		for i, p := range e.curve {
			if i == 1 {
				b.WriteString(" C")
			}
			fmt.Fprintf(b, " %.2f,%.2f", p.x, p.y)
		}
		fmt.Fprintf(b, `" fill="none" stroke="%s" stroke-width="%g"`, color, width)
		if dashed {
			b.WriteString(` stroke-dasharray="5,2"`)
		}
		b.WriteString("/>\n")
	}
	if len(e.arrow) > 0 {
		fmt.Fprintf(b, `<polygon points="%s" fill="%s" stroke="%s" stroke-width="0.8"/>`+"\n", svgPoints(e.arrow), color, color)
	}
}

func writeText(b *bytes.Buffer, t textLine, s string) {
	fmt.Fprintf(b, `<text x="%.2f" y="%.2f" text-anchor="%s" font-size="%.2f" xml:space="preserve">%s</text>`+"\n",
		t.at.x, t.at.y, t.anchor, t.size, html.EscapeString(s))
}

// boxRange is the smallest and largest of one coordinate of a box's corners.
func boxRange(ps []point, coord func(point) float64) (lo, hi float64) {
	lo, hi = coord(ps[0]), coord(ps[0])
	for _, p := range ps[1:] {
		lo, hi = min(lo, coord(p)), max(hi, coord(p))
	}
	return lo, hi
}

func svgPoints(ps []point) string {
	parts := make([]string, len(ps))
	for i, p := range ps {
		parts[i] = fmt.Sprintf("%.2f,%.2f", p.x, p.y)
	}
	return strings.Join(parts, " ")
}
