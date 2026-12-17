package bpfsim

import (
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// Caper's output for "tcp or udp" with -BPF_optimized.
const tcpOrUDP = `l000: ldh [12]
l001: jeq #0x800 , l002 , l005
l002: ldb [23]
l003: jeq #0x6 , l013 , l004
l004: jeq #0x11 , l013 , l014
l005: jeq #0x86dd , l006 , l014
l006: ldb [20]
l007: jeq #0x6 , l013 , l008
l008: jeq #0x2c , l009 , l011
l009: ldb [54]
l010: jeq #0x6 , l013 , l012
l011: jeq #0x11 , l013 , l014
l012: jeq #0x11 , l013 , l014
l013: ret #262144
l014: ret #0
`

func testLayout(t *testing.T, symbolicBPF string) *graphLayout {
	t.Helper()
	if _, err := exec.LookPath("dot"); err != nil {
		t.Skip("Graphviz dot is not installed")
	}
	sf, blocks, err := ParseBPF(symbolicBPF)
	if err != nil {
		t.Fatal(err)
	}
	l, err := layoutProgram(&CaperOut{SockFilters: sf, BpfBlocks: blocks})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// geometry keeps what a packet must not change: the canvas, the boxes and the
// rules in them, and the edges. (Text is placed from the same layout, but a
// marked packet adds footer lines, so it is left out.)
var geometryRe = regexp.MustCompile(`viewBox="[^"]*"|points="[^"]*"|d="[^"]*"|x1="[^"]*" y1="[^"]*"`)

func geometry(svg []byte) []string {
	g := geometryRe.FindAllString(string(svg), -1)
	// Drawing order depends on which edges were taken; positions must not.
	sort.Strings(g)
	return g
}

func TestLayoutIsDeterministic(t *testing.T) {
	path := []Edge{{from: 0, to: 2, cond: true, aReg: 0x800}, {from: 2, to: 13, cond: true, aReg: 6}}
	first := string(testLayout(t, tcpOrUDP).render(path))
	for i := 0; i < 5; i++ {
		if got := string(testLayout(t, tcpOrUDP).render(path)); got != first {
			t.Fatalf("layout %d differs from the first", i+2)
		}
	}
}

func TestEveryPacketGetsTheSameGeometry(t *testing.T) {
	l := testLayout(t, tcpOrUDP)
	paths := map[string][]Edge{
		"ipv4 tcp": {{from: 0, to: 2, cond: true, aReg: 0x800}, {from: 2, to: 13, cond: true, aReg: 6}},
		"ipv6 tcp": {{from: 0, to: 5, cond: false, aReg: 0x86DD}, {from: 5, to: 6, cond: true, aReg: 0x86DD}, {from: 6, to: 13, cond: true, aReg: 6}},
		"arp":      {{from: 0, to: 5, cond: false, aReg: 0x806}, {from: 5, to: 14, cond: false, aReg: 0x806}},
		"no jumps": nil,
	}
	want := geometry(l.render(nil))
	for name, path := range paths {
		svg := l.render(path)
		got := geometry(svg)
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s: geometry differs from an unmarked graph", name)
		}
		for _, e := range path {
			if !strings.Contains(string(svg), footerText(e)) {
				t.Errorf("%s: footer %q missing", name, footerText(e))
			}
		}
	}
}

func TestBothBranchesToTheSameBlock(t *testing.T) {
	l := testLayout(t, "l000: ldb [23]\nl001: jeq #0x6 , l002 , l002\nl002: ret #0\n")
	if len(l.edges) != 2 {
		t.Fatalf("want an edge for jt and one for jf, got %d edges", len(l.edges))
	}
	svg := string(l.render([]Edge{{from: 0, to: 2, cond: false, aReg: 1}}))
	if strings.Count(svg, `stroke-width="2.2"`) != 1 {
		t.Errorf("want exactly the jf edge marked")
	}
}
