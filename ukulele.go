// Package ukulele provides a goldmark extension for inline ukulele chord diagrams.
//
// Register the extension when creating a goldmark instance:
//
//	goldmark.New(goldmark.WithExtensions(&ukulele.Extender{}))
//
// In Markdown, write {ChordName} before the lyric text the chord applies to:
//
//	{C}Happy Birthday {G}to {C}you
//
// Each chord marker and the text following it are rendered as an inline flex
// column: the diagram on top, the lyric below. Columns are as wide as the
// wider of the diagram or the text, so diagrams never overlap and there is no
// blank gap before the lyric. CSS is injected automatically as a <style> block
// at the beginning of any document that contains chord markers.
package ukulele

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Extender is the goldmark extension for inline ukulele chord diagrams.
type Extender struct{}

func (e *Extender) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithInlineParsers(
			util.Prioritized(&chordInlineParser{}, 997),
		),
		parser.WithASTTransformers(
			util.Prioritized(&chordASTTransformer{}, 100),
		),
	)
	m.Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(&chordNodeRenderer{}, 997),
	))
}

// ---------------------------------------------------------------------------
// AST node types
// ---------------------------------------------------------------------------

var (
	kindChordStyle = ast.NewNodeKind("UkuleleChordStyle")
	kindChord      = ast.NewNodeKind("UkuleleChord")
	kindChordGroup = ast.NewNodeKind("UkuleleChordGroup")
	kindChordLyric = ast.NewNodeKind("UkuleleChordLyric")
)

// chordStyleNode is a block-level sentinel inserted once per document.
// Its renderer emits the <style> block for all chord CSS.
type chordStyleNode struct{ ast.BaseBlock }

func (n *chordStyleNode) Kind() ast.NodeKind { return kindChordStyle }
func (n *chordStyleNode) Dump(_ []byte, level int) {
	ast.DumpHelper(n, nil, level, nil, nil)
}

// chordNode is a parsed {ChordName} marker.
type chordNode struct {
	ast.BaseInline
	name string
}

func (n *chordNode) Kind() ast.NodeKind { return kindChord }
func (n *chordNode) Dump(src []byte, level int) {
	ast.DumpHelper(n, src, level, map[string]string{"Name": n.name}, nil)
}

// chordGroupNode wraps one chord + its following inline lyric content.
type chordGroupNode struct{ ast.BaseInline }

func (n *chordGroupNode) Kind() ast.NodeKind { return kindChordGroup }
func (n *chordGroupNode) Dump(_ []byte, level int) {
	ast.DumpHelper(n, nil, level, nil, nil)
}

// chordLyricNode holds the inline lyric text that follows a chord marker.
// It is always the second child of a chordGroupNode.
type chordLyricNode struct{ ast.BaseInline }

func (n *chordLyricNode) Kind() ast.NodeKind { return kindChordLyric }
func (n *chordLyricNode) Dump(_ []byte, level int) {
	ast.DumpHelper(n, nil, level, nil, nil)
}

// ---------------------------------------------------------------------------
// Inline parser
// ---------------------------------------------------------------------------

// chordRE matches {ChordName} inline markers.
// Chord names follow standard music notation: a root note (A–G) with an
// optional accidental (b or #) followed by an optional suffix (m, maj7, etc.).
var chordRE = regexp.MustCompile(`^\{([A-G][b#]?[a-zA-Z0-9]*)\}`)

type chordInlineParser struct{}

func (p *chordInlineParser) Trigger() []byte { return []byte{'{'} }

func (p *chordInlineParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, _ := block.PeekLine()
	m := chordRE.FindSubmatch(line)
	if m == nil {
		return nil
	}
	block.Advance(len(m[0]))
	return &chordNode{name: string(m[1])}
}

// ---------------------------------------------------------------------------
// AST transformer
// ---------------------------------------------------------------------------

// chordASTTransformer rewires paragraphs containing chord nodes and injects
// the CSS style block once at the top of the document.
type chordASTTransformer struct{}

func (t *chordASTTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()

	// Collect paragraphs that contain chord nodes.
	var chorded []ast.Node
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || n.Kind() != ast.KindParagraph {
			return ast.WalkContinue, nil
		}
		if paragraphHasChord(n) {
			chorded = append(chorded, n)
		}
		return ast.WalkSkipChildren, nil
	})

	if len(chorded) == 0 {
		return
	}

	// Inject <style> block once at the start of the document.
	doc.InsertBefore(doc, doc.FirstChild(), &chordStyleNode{})

	// Restructure each chord paragraph.
	for _, para := range chorded {
		restructureChordParagraph(para, source)
	}
}

func paragraphHasChord(n ast.Node) bool {
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if c.Kind() == kindChord {
			return true
		}
	}
	return false
}

// restructureChordParagraph rewrites the children of a paragraph so that
// each chordNode and the inline nodes that follow it are collected into a
// chordGroupNode (chord + chordLyricNode).
//
// Inline content before the first chord is left as direct paragraph children.
//
// When a lyric's trailing text ends with a space, display:block would strip
// it. We instead emit an explicit space node between adjacent chord groups so
// the word gap is preserved.
func restructureChordParagraph(para ast.Node, source []byte) {
	var children []ast.Node
	for c := para.FirstChild(); c != nil; c = c.NextSibling() {
		children = append(children, c)
	}
	for _, c := range children {
		para.RemoveChild(para, c)
	}

	var group *chordGroupNode
	var lyric *chordLyricNode

	finishGroup := func() {
		if group == nil {
			return
		}
		addSpace := false
		if lyric != nil {
			addSpace = nodeEndsWithSpace(lyric, source)
			group.AppendChild(group, lyric)
			lyric = nil
		}
		para.AppendChild(para, group)
		group = nil
		if addSpace {
			para.AppendChild(para, ast.NewString([]byte(" ")))
		}
	}

	for _, c := range children {
		if c.Kind() == kindChord {
			finishGroup()
			group = &chordGroupNode{}
			group.AppendChild(group, c)
			lyric = &chordLyricNode{}
		} else if lyric != nil {
			lyric.AppendChild(lyric, c)
		} else {
			para.AppendChild(para, c)
		}
	}
	finishGroup()
}

// nodeEndsWithSpace reports whether the last text content directly under n
// ends with a space character.
func nodeEndsWithSpace(n ast.Node, source []byte) bool {
	last := n.LastChild()
	if last == nil {
		return false
	}
	if t, ok := last.(*ast.Text); ok {
		v := t.Segment.Value(source)
		return len(v) > 0 && v[len(v)-1] == ' '
	}
	if s, ok := last.(*ast.String); ok {
		return len(s.Value) > 0 && s.Value[len(s.Value)-1] == ' '
	}
	return false
}

// ---------------------------------------------------------------------------
// Renderer
// ---------------------------------------------------------------------------

type chordNodeRenderer struct{}

func (r *chordNodeRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(kindChordStyle, r.renderStyle)
	reg.Register(kindChord, r.renderChord)
	reg.Register(kindChordGroup, r.renderChordGroup)
	reg.Register(kindChordLyric, r.renderChordLyric)
}

func (r *chordNodeRenderer) renderStyle(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		fmt.Fprintf(w, "<style>%s</style>", chordCSS)
	}
	return ast.WalkContinue, nil
}

func (r *chordNodeRenderer) renderChord(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*chordNode)
	shape, ok := chordShapes[n.name]
	if ok {
		fmt.Fprint(w, chordSVG(n.name, shape))
	} else {
		fmt.Fprintf(w, `<span class="uku-chord-unknown">[%s]</span>`, n.name)
	}
	return ast.WalkContinue, nil
}

func (r *chordNodeRenderer) renderChordGroup(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		fmt.Fprint(w, `<span class="uku-chord-group">`)
	} else {
		fmt.Fprint(w, `</span>`)
	}
	return ast.WalkContinue, nil
}

func (r *chordNodeRenderer) renderChordLyric(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		fmt.Fprint(w, `<span class="uku-chord-lyric">`)
	} else {
		fmt.Fprint(w, `</span>`)
	}
	return ast.WalkContinue, nil
}

// ---------------------------------------------------------------------------
// CSS (injected once per document via chordStyleNode)
// ---------------------------------------------------------------------------

const chordCSS = `.uku-chord-group{display:inline-flex;flex-direction:column;vertical-align:bottom}` +
	`.uku-chord-svg{display:block;align-self:flex-start}` +
	`.uku-chord-lyric{display:block}` +
	`.uku-chord-label{font-size:9px;font-weight:bold;font-family:sans-serif}` +
	`.uku-string,.uku-fret{stroke:#333;stroke-width:1}` +
	`.uku-nut{stroke:#333;stroke-width:2.5}` +
	`.uku-dot{fill:#333}` +
	`.uku-open{fill:none;stroke:#333;stroke-width:1.5}` +
	`.uku-muted{font-size:9px;font-family:sans-serif;fill:#333}` +
	`.uku-chord-unknown{font-style:italic;color:#888}`

// ---------------------------------------------------------------------------
// SVG generation
// ---------------------------------------------------------------------------

// SVG layout constants.
const (
	svgW    = 52 // SVG width
	svgH    = 72 // SVG height
	str0    = 6  // leftmost string x
	strSpac = 13 // string x spacing (4 strings: x=6,19,32,45)
	nameY   = 9  // chord name text baseline y
	markY   = 19 // open/muted marker center y
	markR   = 3  // open string circle radius
	nutY    = 24 // top of fret grid / nut y
	fretH   = 11 // fret row height
	fretN   = 4  // number of fret rows
	dotR    = 3  // fingering dot radius
)

// chordSVG returns an inline SVG element showing the chord diagram.
func chordSVG(name string, shape chordShape) string {
	strX := [4]int{str0, str0 + strSpac, str0 + 2*strSpac, str0 + 3*strSpac}
	lastStrX := strX[3]
	lastFretY := nutY + fretN*fretH

	var b strings.Builder
	fmt.Fprintf(&b,
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" class="uku-chord-svg">`,
		svgW, svgH, svgW, svgH)

	fmt.Fprintf(&b,
		`<text x="%d" y="%d" text-anchor="middle" class="uku-chord-label">%s</text>`,
		svgW/2, nameY, name)

	fmt.Fprintf(&b,
		`<line x1="%d" y1="%d" x2="%d" y2="%d" class="uku-nut"/>`,
		strX[0], nutY, lastStrX, nutY)

	for _, x := range strX {
		fmt.Fprintf(&b,
			`<line x1="%d" y1="%d" x2="%d" y2="%d" class="uku-string"/>`,
			x, nutY, x, lastFretY)
	}

	for i := 1; i <= fretN; i++ {
		y := nutY + i*fretH
		fmt.Fprintf(&b,
			`<line x1="%d" y1="%d" x2="%d" y2="%d" class="uku-fret"/>`,
			strX[0], y, lastStrX, y)
	}

	for i, fret := range shape.frets {
		x := strX[i]
		switch {
		case fret < 0:
			fmt.Fprintf(&b,
				`<text x="%d" y="%d" text-anchor="middle" class="uku-muted">✕</text>`,
				x, markY)
		case fret == 0:
			fmt.Fprintf(&b,
				`<circle cx="%d" cy="%d" r="%d" class="uku-open"/>`,
				x, markY, markR)
		default:
			dotY := nutY + fret*fretH - fretH/2
			fmt.Fprintf(&b,
				`<circle cx="%d" cy="%d" r="%d" class="uku-dot"/>`,
				x, dotY, dotR)
		}
	}

	fmt.Fprint(&b, `</svg>`)
	return b.String()
}
