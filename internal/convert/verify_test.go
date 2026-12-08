package convert

import (
	"strings"
	"testing"
)

// twoSlides is a deck as the converter writes one: an end_slide directive
// between the slides, a note on the first.
const twoSlides = `Opening
=======

Welcome everyone.

<!-- speaker_note:
Say hello.
-->

<!-- end_slide -->

Agenda
======

* one
* two
`

// A raw code fence in slide 1 swallows the end_slide after it, so the deck
// holds one slide where two were written (spec 5.7, measured in R2).
func TestVerifyReportsASwallowedEndSlide(t *testing.T) {
	deck := strings.Replace(twoSlides, "Welcome everyone.", "```\nWelcome everyone.", 1)
	err := Verify(deck, 2, 1)
	if err == nil {
		t.Fatal("Verify() = nil, want an error")
	}
	for _, want := range []string{"expected 2 slides", "parsed 1"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Verify() error %q does not contain %q", err, want)
		}
	}
}

func TestVerifyAcceptsAMatchingDeck(t *testing.T) {
	if err := Verify(twoSlides, 2, 1); err != nil {
		t.Errorf("Verify() = %v, want nil", err)
	}
}

// A note that is read as slide text, or lost, shows as a different count of
// slides that carry notes.
func TestVerifyReportsAMissingNote(t *testing.T) {
	err := Verify(twoSlides, 2, 2)
	if err == nil {
		t.Fatal("Verify() = nil, want an error")
	}
	for _, want := range []string{"expected 2 slides with notes", "parsed 1"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Verify() error %q does not contain %q", err, want)
		}
	}
}

func TestVerifyReportsBothMismatches(t *testing.T) {
	deck := strings.Replace(twoSlides, "Welcome everyone.", "```\nWelcome everyone.", 1)
	err := Verify(deck, 3, 2)
	if err == nil {
		t.Fatal("Verify() = nil, want an error")
	}
	// The fence is never closed, so the note inside it is code too.
	for _, want := range []string{"expected 3 slides, parsed 1", "expected 2 slides with notes, parsed 0"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Verify() error %q does not contain %q", err, want)
		}
	}
}

func TestVerifyReportsADeckThatDoesNotParse(t *testing.T) {
	err := Verify("---\ntitle: [unclosed\n---\n\nBody\n", 1, 0)
	if err == nil || !strings.Contains(err.Error(), "front matter") {
		t.Errorf("Verify() = %v, want the front matter error", err)
	}
	if err := Verify("<!-- end_slide -->\n", 1, 0); err == nil || !strings.Contains(err.Error(), "no slides") {
		t.Errorf("Verify() = %v, want the no slides error", err)
	}
}

// The same fault in a later slide: slide 2 opens a fence that is never
// closed, so slide 3 is swallowed with it.
func TestVerifyReportsAFenceThatSwallowsTheNextSlide(t *testing.T) {
	deck := twoSlides + "\n<!-- end_slide -->\n\n```\nnot closed\n\n<!-- end_slide -->\n\nClosing\n=======\n"
	err := Verify(deck, 4, 1)
	if err == nil || !strings.Contains(err.Error(), "expected 4 slides, parsed 3") {
		t.Errorf("Verify() = %v, want expected 4 slides, parsed 3", err)
	}
}
