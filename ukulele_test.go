package ukulele

import (
	"bytes"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
)

func renderMD(t *testing.T, md string) string {
	t.Helper()
	gm := goldmark.New(goldmark.WithExtensions(&Extender{}))
	var buf bytes.Buffer
	if err := gm.Convert([]byte(md), &buf); err != nil {
		t.Fatalf("Convert(%q): %v", md, err)
	}
	return buf.String()
}

func TestChordRendering(t *testing.T) {
	for _, tt := range []struct {
		name     string
		input    string
		contains []string
		excludes []string
	}{
		{
			name:  "KnownChordProducesSVG",
			input: "{Am}lyrics",
			contains: []string{
				`class="uku-chord-group"`,
				`class="uku-chord-svg"`,
				`Am`,
				`lyrics`,
			},
		},
		{
			name:  "CSSInjectedOnce",
			input: "{C}Happy Birthday {G}to {C}you",
			contains: []string{
				`<style>`,
				`.uku-chord-group`,
			},
		},
		{
			name:  "CSSNotInjectedWithoutChords",
			input: "No chords here.",
			excludes: []string{
				`<style>`,
				`uku-chord`,
			},
		},
		{
			name:  "LyricTextInsideGroup",
			input: "{Am}Happy Birthday",
			contains: []string{
				`class="uku-chord-lyric">Happy Birthday`,
			},
		},
		{
			name:  "SpaceBetweenAdjacentChordGroups",
			input: "{C}Happy Birthday {G}To {C}You",
			contains: []string{
				`</span></span> <span class="uku-chord-group">`,
			},
		},
		{
			// Csus4 matches the syntax but is not in the chord data.
			name:  "UnknownChordFallback",
			input: "{Csus4}lyrics",
			contains: []string{
				`class="uku-chord-group"`,
				`class="uku-chord-unknown"`,
				`[Csus4]`,
			},
			excludes: []string{`class="uku-chord-svg"`},
		},
		{
			// {notachord} doesn't start with A–G so it passes through as literal text.
			name:  "NonChordBracesPassThrough",
			input: "{notachord}",
			excludes: []string{`class="uku-chord-group"`},
		},
		{
			name:  "AllOpenStringsChord",
			input: "{Am7}lyrics",
			// Am7 = [0,0,0,0]: all open strings, no dots.
			contains: []string{`class="uku-open"`},
			excludes: []string{`class="uku-dot"`},
		},
		{
			name:  "TextBeforeFirstChord",
			input: "Play {Am}something",
			contains: []string{
				`Play `,
				`class="uku-chord-group"`,
				`class="uku-chord-lyric">something`,
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := renderMD(t, tt.input)
			for _, want := range tt.contains {
				if !strings.Contains(got, want) {
					t.Errorf("renderMD(%q) = %q, want it to contain %q", tt.input, got, want)
				}
			}
			for _, exclude := range tt.excludes {
				if strings.Contains(got, exclude) {
					t.Errorf("renderMD(%q) = %q, want it not to contain %q", tt.input, got, exclude)
				}
			}
		})
	}
}

func TestChordDataEnharmonics(t *testing.T) {
	// Enharmonic equivalents must have identical fingerings.
	pairs := [][2]string{
		{"C#", "Db"}, {"D#", "Eb"}, {"F#", "Gb"}, {"G#", "Ab"}, {"A#", "Bb"},
		{"C#m", "Dbm"}, {"D#m", "Ebm"}, {"F#m", "Gbm"}, {"G#m", "Abm"}, {"A#m", "Bbm"},
	}
	for _, pair := range pairs {
		a, aOK := chordShapes[pair[0]]
		b, bOK := chordShapes[pair[1]]
		if !aOK {
			t.Errorf("chordShapes[%q] missing", pair[0])
			continue
		}
		if !bOK {
			t.Errorf("chordShapes[%q] missing", pair[1])
			continue
		}
		if a != b {
			t.Errorf("chordShapes[%q] = %v, chordShapes[%q] = %v, want equal",
				pair[0], a, pair[1], b)
		}
	}
}
