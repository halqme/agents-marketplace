package main

import (
	"fmt"
	"strings"
	"sync"
	"unicode"
)

type unitKind string

const (
	sentenceUnit  unitKind = "sentence"
	paragraphUnit unitKind = "paragraph"
)

// unit is one thing the reader must judge: a sentence, or a paragraph after
// all of its sentences.
type unit struct {
	ID        string
	Kind      unitKind
	Text      string
	Paragraph int      // 1-based
	Words     []string // sentence units only
	Prev      string   // neighbouring sentence or paragraph, for context
	Next      string
	handed    bool
	judgment  *Judgment
}

// WordMeaning is the reader's gloss of one listed word.
type WordMeaning struct {
	Word    string `json:"word" jsonschema:"the word exactly as listed for the unit"`
	Meaning string `json:"meaning" jsonschema:"what the word means here, in your own words, in the text's language"`
}

// Issue is a problem the reader found in a unit.
type Issue struct {
	Quote      string `json:"quote" jsonschema:"the exact span of the unit's text the problem is in"`
	Problem    string `json:"problem" jsonschema:"what a reader would misread, fail to recover, or stumble on, and why"`
	Suggestion string `json:"suggestion,omitempty" jsonschema:"a possible rewrite of the quoted span"`
}

// Judgment is what the reader writes for a unit.
type Judgment struct {
	Paraphrase string        `json:"paraphrase" jsonschema:"sentence: the sentence restated in plain words; paragraph: the paragraph's point in one sentence"`
	Link       string        `json:"link,omitempty" jsonschema:"paragraph only: how this paragraph follows from the previous one (not needed for the first paragraph)"`
	Words      []WordMeaning `json:"words,omitempty" jsonschema:"sentence only: a meaning for every listed word"`
	Issues     []Issue       `json:"issues,omitempty" jsonschema:"problems found; leave empty when the unit reads well"`
}

type ledger struct {
	ID     string
	Source string
	Units  []*unit
	byID   map[string]*unit
}

type store struct {
	mu      sync.Mutex
	seg     *segmenter
	ledgers map[string]*ledger
	nextID  int
}

func newStore(seg *segmenter) *store {
	return &store{seg: seg, ledgers: map[string]*ledger{}}
}

// open builds a ledger: each paragraph's sentences, then the paragraph itself
// when it has more than one sentence.
func (s *store) open(source, text string) (*ledger, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	l := &ledger{ID: fmt.Sprintf("L%d", s.nextID), Source: source, byID: map[string]*unit{}}

	var paragraphs [][]string
	for _, blocks := range splitParagraphs(text) {
		var sentences []string
		for _, b := range blocks {
			sentences = append(sentences, splitSentences(b.text)...)
		}
		if len(sentences) > 0 {
			paragraphs = append(paragraphs, sentences)
		}
	}
	if len(paragraphs) == 0 {
		return nil, fmt.Errorf("no prose found to read")
	}

	var sentenceUnits []*unit
	var paragraphUnits []*unit
	sentenceCount := 0
	for p, sentences := range paragraphs {
		for _, text := range sentences {
			sentenceCount++
			u := &unit{ID: fmt.Sprintf("s%d", sentenceCount), Kind: sentenceUnit, Text: text, Paragraph: p + 1, Words: s.seg.contentWords(text)}
			sentenceUnits = append(sentenceUnits, u)
			l.Units = append(l.Units, u)
		}
		if len(sentences) > 1 {
			u := &unit{ID: fmt.Sprintf("p%d", p+1), Kind: paragraphUnit, Text: strings.Join(sentences, ""), Paragraph: p + 1}
			paragraphUnits = append(paragraphUnits, u)
			l.Units = append(l.Units, u)
		}
	}
	link(sentenceUnits)
	link(paragraphUnits)
	for _, u := range l.Units {
		l.byID[u.ID] = u
	}
	s.ledgers[l.ID] = l
	return l, nil
}

func link(units []*unit) {
	for i, u := range units {
		if i > 0 {
			u.Prev = units[i-1].Text
		}
		if i+1 < len(units) {
			u.Next = units[i+1].Text
		}
	}
}

func (s *store) get(id string) (*ledger, error) {
	l, ok := s.ledgers[id]
	if !ok {
		return nil, fmt.Errorf("unknown ledger %q; call close_reading_open first", id)
	}
	return l, nil
}

// next hands out the first pending unit nobody has been handed yet, so
// parallel readers get different units. When every pending unit has been
// handed out, it repeats the earliest pending one.
func (l *ledger) next() *unit {
	var firstPending *unit
	for _, u := range l.Units {
		if u.judgment != nil {
			continue
		}
		if !u.handed {
			u.handed = true
			return u
		}
		if firstPending == nil {
			firstPending = u
		}
	}
	return firstPending
}

func (l *ledger) pending() []*unit {
	var out []*unit
	for _, u := range l.Units {
		if u.judgment == nil {
			out = append(out, u)
		}
	}
	return out
}

func (l *ledger) firstParagraphUnit() *unit {
	for _, u := range l.Units {
		if u.Kind == paragraphUnit {
			return u
		}
	}
	return nil
}

// validate checks the judgment's form, never its content: every listed word
// has a meaning, the paraphrase is the reader's own words, and each issue
// quotes the unit's actual text.
func (l *ledger) validate(u *unit, j Judgment) []string {
	var problems []string
	paraphrase := normalize(j.Paraphrase)
	switch {
	case paraphrase == "":
		problems = append(problems, "paraphrase is empty")
	case paraphrase == normalize(u.Text) || (len([]rune(u.Text)) > 10 && strings.Contains(paraphrase, normalize(u.Text))):
		problems = append(problems, "paraphrase copies the text; restate it in your own words")
	}

	switch u.Kind {
	case sentenceUnit:
		if j.Link != "" {
			problems = append(problems, "link is for paragraph units only")
		}
		given := map[string]string{}
		for _, w := range j.Words {
			given[w.Word] = w.Meaning
		}
		for _, w := range u.Words {
			meaning, ok := given[w]
			switch {
			case !ok:
				problems = append(problems, fmt.Sprintf("no meaning for %q", w))
			case normalize(meaning) == "":
				problems = append(problems, fmt.Sprintf("empty meaning for %q", w))
			case normalize(meaning) == normalize(w):
				problems = append(problems, fmt.Sprintf("meaning for %q only repeats the word", w))
			}
			delete(given, w)
		}
		for w := range given {
			problems = append(problems, fmt.Sprintf("%q is not one of this unit's words", w))
		}
	case paragraphUnit:
		if len(j.Words) > 0 {
			problems = append(problems, "words are for sentence units only")
		}
		if u != l.firstParagraphUnit() && normalize(j.Link) == "" {
			problems = append(problems, "link is empty; say how this paragraph follows from the previous one")
		}
	}

	for i, issue := range j.Issues {
		switch {
		case issue.Quote == "":
			problems = append(problems, fmt.Sprintf("issue %d has no quote", i+1))
		case !strings.Contains(u.Text, issue.Quote):
			problems = append(problems, fmt.Sprintf("issue %d quotes %q, which is not in the unit's text", i+1, issue.Quote))
		}
		if normalize(issue.Problem) == "" {
			problems = append(problems, fmt.Sprintf("issue %d has no problem", i+1))
		}
	}
	return problems
}

func normalize(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsPunct(r) {
			return -1
		}
		return r
	}, s)
}

func (l *ledger) progress() string {
	done := len(l.Units) - len(l.pending())
	return fmt.Sprintf("%d/%d units judged", done, len(l.Units))
}

// render shows a unit the way the reader should take it in.
func (u *unit) render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "unit: %s (%s, paragraph %d)\n", u.ID, u.Kind, u.Paragraph)
	if u.Prev != "" {
		fmt.Fprintf(&b, "before: %s\n", u.Prev)
	}
	fmt.Fprintf(&b, "TEXT: %s\n", u.Text)
	if u.Next != "" {
		fmt.Fprintf(&b, "after: %s\n", u.Next)
	}
	switch u.Kind {
	case sentenceUnit:
		if len(u.Words) > 0 {
			fmt.Fprintf(&b, "words to gloss: %s\n", strings.Join(u.Words, ", "))
		} else {
			b.WriteString("words to gloss: (none)\n")
		}
		b.WriteString("write: paraphrase (the sentence in plain words), words (a meaning for each listed word as used here), issues\n")
	case paragraphUnit:
		b.WriteString("write: paraphrase (the paragraph's point in one sentence), link (how it follows from the previous paragraph), issues\n")
	}
	return b.String()
}

// report lists every issue in text order, with each paragraph's point as a
// heading, so the findings can be checked against the whole.
func (l *ledger) report(full bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Close reading: %s\n\n", l.Source)
	issues := 0
	paragraph := 0
	for _, u := range l.Units {
		if u.Paragraph != paragraph {
			paragraph = u.Paragraph
			fmt.Fprintf(&b, "## Paragraph %d\n\n", paragraph)
			if p, ok := l.byID[fmt.Sprintf("p%d", paragraph)]; ok {
				fmt.Fprintf(&b, "Point: %s\n", p.judgment.Paraphrase)
				if p.judgment.Link != "" {
					fmt.Fprintf(&b, "Link: %s\n", p.judgment.Link)
				}
				b.WriteString("\n")
			} else {
				fmt.Fprintf(&b, "Text: %s\n\n", u.Text)
			}
		}
		j := u.judgment
		if full && u.Kind == sentenceUnit {
			fmt.Fprintf(&b, "- %s: %s\n  - paraphrase: %s\n", u.ID, u.Text, j.Paraphrase)
			for _, w := range j.Words {
				fmt.Fprintf(&b, "  - %s: %s\n", w.Word, w.Meaning)
			}
		}
		for _, issue := range j.Issues {
			issues++
			fmt.Fprintf(&b, "- [%s] 「%s」: %s", u.ID, issue.Quote, issue.Problem)
			if issue.Suggestion != "" {
				fmt.Fprintf(&b, " → %s", issue.Suggestion)
			}
			b.WriteString("\n")
		}
		if full || len(j.Issues) > 0 {
			b.WriteString("\n")
		}
	}
	fmt.Fprintf(&b, "%d units, %d issues.\n", len(l.Units), issues)
	return b.String()
}
