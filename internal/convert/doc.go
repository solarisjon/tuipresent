// Package convert turns a PowerPoint presentation model into a tuipresent
// markdown deck.
//
// Deck is the entry point. A slide that has text placeholders is written from
// them (the placeholder path); a slide made only of loose text boxes is laid out
// by a conservative guesser that reads font sizes and positions, and refuses to
// guess, writing plain paragraphs and a warning, when it cannot decide (the
// fallback layer, fallback.go).
//
// The escaping functions make arbitrary slide text safe in each dialect of the
// deck language (body markdown, table cells, titles, speaker notes, link
// destinations), and Verify checks that a produced deck parses into the slides
// and notes that were meant.
//
// The package is pure: it does no file or terminal access.
package convert
