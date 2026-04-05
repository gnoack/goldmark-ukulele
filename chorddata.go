package ukulele

// chordShape defines the fret positions for a ukulele chord.
// The four values correspond to the G, C, E, A strings (left to right
// in the chord diagram). Values: -1=muted, 0=open, 1–4=fret number.
type chordShape struct {
	frets [4]int
}

// chordShapes maps chord names to their standard ukulele fingering.
// Strings are ordered G-C-E-A (left to right in the chord diagram).
var chordShapes = map[string]chordShape{
	// Major chords
	"C":  {[4]int{0, 0, 0, 3}},
	"Db": {[4]int{1, 1, 1, 4}},
	"C#": {[4]int{1, 1, 1, 4}},
	"D":  {[4]int{2, 2, 2, 0}},
	"Eb": {[4]int{0, 3, 3, 1}},
	"D#": {[4]int{0, 3, 3, 1}},
	"E":  {[4]int{4, 4, 4, 2}},
	"F":  {[4]int{2, 0, 1, 0}},
	"Gb": {[4]int{3, 1, 2, 1}},
	"F#": {[4]int{3, 1, 2, 1}},
	"G":  {[4]int{0, 2, 3, 2}},
	"Ab": {[4]int{1, 3, 4, 3}},
	"G#": {[4]int{1, 3, 4, 3}},
	"A":  {[4]int{2, 1, 0, 0}},
	"Bb": {[4]int{3, 2, 1, 1}},
	"A#": {[4]int{3, 2, 1, 1}},
	"B":  {[4]int{4, 3, 2, 2}},

	// Minor chords
	"Cm":  {[4]int{0, 3, 3, 3}},
	"Dbm": {[4]int{1, 4, 4, 4}},
	"C#m": {[4]int{1, 4, 4, 4}},
	"Dm":  {[4]int{2, 2, 1, 0}},
	"Ebm": {[4]int{3, 3, 2, 1}},
	"D#m": {[4]int{3, 3, 2, 1}},
	"Em":  {[4]int{0, 4, 3, 2}},
	"Fm":  {[4]int{1, 0, 1, 3}},
	"Gbm": {[4]int{2, 1, 2, 0}},
	"F#m": {[4]int{2, 1, 2, 0}},
	"Gm":  {[4]int{0, 2, 3, 1}},
	"Abm": {[4]int{1, 3, 4, 2}},
	"G#m": {[4]int{1, 3, 4, 2}},
	"Am":  {[4]int{2, 0, 0, 0}},
	"Bbm": {[4]int{3, 1, 1, 1}},
	"A#m": {[4]int{3, 1, 1, 1}},
	"Bm":  {[4]int{4, 2, 2, 2}},

	// Dominant 7th chords
	"C7":  {[4]int{0, 0, 0, 1}},
	"D7":  {[4]int{2, 2, 2, 3}},
	"E7":  {[4]int{1, 2, 0, 2}},
	"F7":  {[4]int{2, 3, 1, 3}},
	"G7":  {[4]int{0, 2, 1, 2}},
	"A7":  {[4]int{0, 1, 0, 0}},
	"B7":  {[4]int{4, 3, 2, 0}},
	"Bb7": {[4]int{1, 2, 1, 1}},

	// Minor 7th chords
	"Am7": {[4]int{0, 0, 0, 0}},
	"Dm7": {[4]int{2, 2, 1, 3}},
	"Em7": {[4]int{0, 2, 0, 2}},
	"Gm7": {[4]int{0, 2, 1, 1}},
	"Cm7": {[4]int{3, 3, 3, 3}},
	"Bm7": {[4]int{2, 2, 2, 2}},
	"Fm7": {[4]int{1, 3, 1, 3}},

	// Major 7th chords
	"Cmaj7": {[4]int{0, 0, 0, 2}},
	"Fmaj7": {[4]int{2, 4, 1, 0}},
	"Gmaj7": {[4]int{0, 2, 2, 2}},
	"Amaj7": {[4]int{1, 1, 0, 0}},
	"Dmaj7": {[4]int{2, 2, 2, 4}},
	"Emaj7": {[4]int{1, 3, 0, 2}},
}
