package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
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
	ID        string    `json:"id"`
	Kind      unitKind  `json:"kind"`
	Text      string    `json:"text"`
	Paragraph int       `json:"paragraph"`       // 1-based
	Words     []string  `json:"words,omitempty"` // sentence units only
	Refs      []string  `json:"refs,omitempty"`  // sentence units only
	Prev      string    `json:"prev,omitempty"`  // neighbouring sentence or paragraph, for context
	Next      string    `json:"next,omitempty"`
	Judgment  *Judgment `json:"judgment,omitempty"`
	handed    bool
}

// WordMeaning is the reader's gloss of one listed word.
type WordMeaning struct {
	Word    string `json:"word" jsonschema:"the word exactly as listed for the unit"`
	Meaning string `json:"meaning" jsonschema:"what the word means here, in your own words, in the text's language"`
}

// Referent is what the reader takes a listed reference to stand for.
type Referent struct {
	Ref      string `json:"ref" jsonschema:"the reference exactly as listed for the unit"`
	RefersTo string `json:"refers_to" jsonschema:"what it stands for, written out in full; if the text does not settle it, say so and record an issue"`
}

// Issue is a problem the reader found in a unit.
type Issue struct {
	Quote      string `json:"quote" jsonschema:"the exact span of the unit's text the problem is in"`
	Problem    string `json:"problem" jsonschema:"what a reader would misread, fail to recover, or stumble on, and why"`
	Suggestion string `json:"suggestion,omitempty" jsonschema:"a possible rewrite of the quoted span"`
}

// Judgment is what the reader writes for a unit.
type Judgment struct {
	Paraphrase string        `json:"paraphrase" jsonschema:"sentence: the sentence restated in plain words, with every omitted subject and object and every reference written out; paragraph: the paragraph's point in one sentence"`
	Subject    string        `json:"subject,omitempty" jsonschema:"sentence only: who or what the main predicate is about (the doer, for an action), named even when the sentence omits it; for a sentence with no predicate, say so"`
	Link       string        `json:"link,omitempty" jsonschema:"paragraph only: how this paragraph follows from the previous one (not needed for the first paragraph)"`
	Words      []WordMeaning `json:"words,omitempty" jsonschema:"sentence only: a meaning for every listed word"`
	Referents  []Referent    `json:"referents,omitempty" jsonschema:"sentence only: what every listed reference stands for"`
	Issues     []Issue       `json:"issues,omitempty" jsonschema:"problems found; leave empty when the unit reads well"`
}

type ledger struct {
	ID     string  `json:"id"`
	Source string  `json:"source"`
	Units  []*unit `json:"units"`
	byID   map[string]*unit
}

func (l *ledger) index() {
	l.byID = map[string]*unit{}
	for _, u := range l.Units {
		l.byID[u.ID] = u
	}
}

// store keeps ledgers in memory and, when dir is set, as one JSON file each,
// so a restarted server resumes where the reading stopped.
type store struct {
	mu      sync.Mutex
	seg     *segmenter
	dir     string
	ledgers map[string]*ledger
}

// ledgerTTL is how long an untouched ledger file is kept.
const ledgerTTL = 30 * 24 * time.Hour

func newStore(seg *segmenter, dir string) *store {
	s := &store{seg: seg, dir: dir, ledgers: map[string]*ledger{}}
	if dir != "" {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > ledgerTTL {
				os.Remove(filepath.Join(dir, e.Name()))
			}
		}
	}
	return s
}

// ledgerID names a ledger after its source and text, so opening the same text
// again resumes the same ledger.
func ledgerID(source, text string) string {
	sum := sha256.Sum256([]byte(source + "\x00" + text))
	return "L" + hex.EncodeToString(sum[:6])
}

// open returns the ledger for the text, resuming a saved one when it exists.
// A new ledger holds each paragraph's sentences, then the paragraph itself
// when it has more than one sentence.
func (s *store) open(source, text string) (l *ledger, resumed bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := ledgerID(source, text)
	if l, err := s.get(id); err == nil {
		return l, true, nil
	}
	l = &ledger{ID: id, Source: source}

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
		return nil, false, fmt.Errorf("no prose found to read")
	}

	var sentenceUnits []*unit
	var paragraphUnits []*unit
	sentenceCount := 0
	for p, sentences := range paragraphs {
		for _, text := range sentences {
			sentenceCount++
			a := s.seg.analyze(text)
			u := &unit{ID: fmt.Sprintf("s%d", sentenceCount), Kind: sentenceUnit, Text: text, Paragraph: p + 1, Words: a.words, Refs: a.refs}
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
	l.index()
	s.ledgers[l.ID] = l
	if err := s.save(l); err != nil {
		return nil, false, err
	}
	return l, false, nil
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

// get returns a ledger from memory, or loads it from disk.
func (s *store) get(id string) (*ledger, error) {
	if l, ok := s.ledgers[id]; ok {
		return l, nil
	}
	if s.dir != "" && !strings.ContainsAny(id, `/\.`) {
		data, err := os.ReadFile(s.path(id))
		if err == nil {
			var l ledger
			if err := json.Unmarshal(data, &l); err != nil {
				return nil, fmt.Errorf("ledger %s is unreadable: %w", id, err)
			}
			l.index()
			s.ledgers[id] = &l
			return &l, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	return nil, fmt.Errorf("unknown ledger %q; call close_reading_open first", id)
}

func (s *store) path(id string) string {
	return filepath.Join(s.dir, id+".json")
}

// save writes the ledger to disk, replacing the earlier copy atomically.
func (s *store) save(l *ledger) error {
	if s.dir == "" {
		return nil
	}
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, l.ID+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path(l.ID))
}

// next hands out the first pending unit nobody has been handed yet, so
// parallel readers get different units. When every pending unit has been
// handed out, it repeats the earliest pending one.
func (l *ledger) next() *unit {
	var firstPending *unit
	for _, u := range l.Units {
		if u.Judgment != nil {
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
		if u.Judgment == nil {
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
		if normalize(j.Subject) == "" {
			problems = append(problems, "subject is empty; name who or what the main predicate is about, even when the sentence omits it")
		}
		words := map[string]string{}
		for _, w := range j.Words {
			words[w.Word] = w.Meaning
		}
		problems = append(problems, checkCovered(u.Words, words, "meaning", "word")...)
		refs := map[string]string{}
		for _, r := range j.Referents {
			refs[r.Ref] = r.RefersTo
		}
		problems = append(problems, checkCovered(u.Refs, refs, "referent", "reference")...)
	case paragraphUnit:
		if len(j.Words) > 0 || len(j.Referents) > 0 || j.Subject != "" {
			problems = append(problems, "subject, words, and referents are for sentence units only")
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

// checkCovered checks that every listed item has a non-trivial answer and that
// no answer is for an item that was not listed.
func checkCovered(listed []string, given map[string]string, answer, item string) []string {
	var problems []string
	for _, w := range listed {
		a, ok := given[w]
		switch {
		case !ok:
			problems = append(problems, fmt.Sprintf("no %s for %q", answer, w))
		case normalize(a) == "":
			problems = append(problems, fmt.Sprintf("empty %s for %q", answer, w))
		case normalize(a) == normalize(w):
			problems = append(problems, fmt.Sprintf("%s for %q only repeats it", answer, w))
		}
		delete(given, w)
	}
	for w := range given {
		problems = append(problems, fmt.Sprintf("%q is not one of this unit's %ss", w, item))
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
		fmt.Fprintf(&b, "words to gloss: %s\n", listOrNone(u.Words))
		fmt.Fprintf(&b, "references to resolve: %s\n", listOrNone(u.Refs))
		b.WriteString("write: paraphrase (the sentence in plain words, omitted subjects and objects written out), subject (who or what the main predicate is about), words (a meaning for each listed word as used here), referents (what each listed reference stands for), issues\n")
	case paragraphUnit:
		b.WriteString("write: paraphrase (the paragraph's point in one sentence), link (how it follows from the previous paragraph), issues\n")
	}
	return b.String()
}

func listOrNone(items []string) string {
	if len(items) == 0 {
		return "(none)"
	}
	return strings.Join(items, ", ")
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
				fmt.Fprintf(&b, "Point: %s\n", p.Judgment.Paraphrase)
				if p.Judgment.Link != "" {
					fmt.Fprintf(&b, "Link: %s\n", p.Judgment.Link)
				}
				b.WriteString("\n")
			} else {
				fmt.Fprintf(&b, "Text: %s\n\n", u.Text)
			}
		}
		j := u.Judgment
		if full && u.Kind == sentenceUnit {
			fmt.Fprintf(&b, "- %s: %s\n  - paraphrase: %s\n  - subject: %s\n", u.ID, u.Text, j.Paraphrase, j.Subject)
			for _, r := range j.Referents {
				fmt.Fprintf(&b, "  - %s → %s\n", r.Ref, r.RefersTo)
			}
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
