// Package convert turns a PowerPoint presentation model into a tuipresent
// markdown deck. This part holds the escaping functions that make arbitrary
// slide text safe in each dialect of the deck language (body markdown, table
// cells, titles, speaker notes), and Verify, which checks that a produced
// deck parses into the slides and notes that were meant.
//
// The package is pure: it does no file or terminal access.
package convert
