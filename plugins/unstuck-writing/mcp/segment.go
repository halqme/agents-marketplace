package main

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/ikawaha/kagome-dict/ipa"
	"github.com/ikawaha/kagome/v2/tokenizer"
)

// block is a run of text that sentence splitting treats as one stretch:
// a heading, a list item, a quote line, or the joined lines of a plain paragraph.
type block struct {
	text string
}

var (
	fencePattern   = regexp.MustCompile("^\\s*(```|~~~)")
	headingPattern = regexp.MustCompile(`^\s{0,3}#{1,6}\s+`)
	itemPattern    = regexp.MustCompile(`^\s*([-*+]|\d+[.)])\s+`)
	quotePattern   = regexp.MustCompile(`^\s*>\s?`)
	tablePattern   = regexp.MustCompile(`^\s*\|`)
	inlineCode     = regexp.MustCompile("`[^`]*`")
	urlPattern     = regexp.MustCompile(`https?://[^\s)>\]」]+`)
)

// splitParagraphs splits Markdown-ish text into paragraphs of blocks. Fenced
// code is skipped; headings stand alone; list items, quote lines, and table
// rows each form their own block; other consecutive lines are joined.
func splitParagraphs(text string) [][]block {
	var paragraphs [][]block
	var current []block
	var plain []string
	inFence := false

	flushPlain := func() {
		if len(plain) > 0 {
			current = append(current, block{text: joinLines(plain)})
			plain = nil
		}
	}
	flushParagraph := func() {
		flushPlain()
		if len(current) > 0 {
			paragraphs = append(paragraphs, current)
			current = nil
		}
	}

	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if fencePattern.MatchString(line) {
			flushParagraph()
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			flushParagraph()
		case headingPattern.MatchString(line):
			flushParagraph()
			paragraphs = append(paragraphs, []block{{text: strings.TrimSpace(headingPattern.ReplaceAllString(line, ""))}})
		case itemPattern.MatchString(line):
			flushPlain()
			current = append(current, block{text: strings.TrimSpace(itemPattern.ReplaceAllString(line, ""))})
		case quotePattern.MatchString(line):
			flushPlain()
			if body := strings.TrimSpace(quotePattern.ReplaceAllString(line, "")); body != "" {
				current = append(current, block{text: body})
			}
		case tablePattern.MatchString(line):
			flushPlain()
			if row := tableRow(trimmed); row != "" {
				current = append(current, block{text: row})
			}
		default:
			plain = append(plain, trimmed)
		}
	}
	flushParagraph()
	return paragraphs
}

// tableRow returns a table row's cells joined with " | ", or "" for a delimiter row.
func tableRow(line string) string {
	cells := strings.Split(strings.Trim(line, "|"), "|")
	var kept []string
	for _, cell := range cells {
		cell = strings.TrimSpace(cell)
		if strings.Trim(cell, ":-") == "" {
			continue
		}
		kept = append(kept, cell)
	}
	return strings.Join(kept, " | ")
}

// joinLines joins hard-wrapped lines: with nothing between Japanese text, and
// with a space where both sides are ASCII letters or digits.
func joinLines(lines []string) string {
	var b strings.Builder
	for i, line := range lines {
		if i > 0 {
			prev := []rune(lines[i-1])
			next := []rune(line)
			if isASCIIAlnum(prev[len(prev)-1]) && isASCIIAlnum(next[0]) {
				b.WriteByte(' ')
			}
		}
		b.WriteString(line)
	}
	return b.String()
}

func isASCIIAlnum(r rune) bool {
	return r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r))
}

var (
	openers = map[rune]rune{'「': '」', '『': '』', '（': '）', '(': ')', '【': '】', '［': '］', '〔': '〕', '“': '”'}
	enders  = map[rune]bool{'。': true, '！': true, '？': true, '!': true, '?': true}
)

// splitSentences splits a block at sentence-ending punctuation that is not
// inside brackets or quotes, so 「〜。」 stays in its sentence.
func splitSentences(text string) []string {
	var sentences []string
	var stack []rune
	var b strings.Builder
	runes := []rune(text)
	for i, r := range runes {
		b.WriteRune(r)
		if closer, ok := openers[r]; ok {
			stack = append(stack, closer)
			continue
		}
		if len(stack) > 0 && r == stack[len(stack)-1] {
			stack = stack[:len(stack)-1]
			continue
		}
		if len(stack) > 0 || !enders[r] {
			continue
		}
		// Keep runs like "！？" together.
		if i+1 < len(runes) && enders[runes[i+1]] {
			continue
		}
		if s := strings.TrimSpace(b.String()); s != "" {
			sentences = append(sentences, s)
		}
		b.Reset()
	}
	if s := strings.TrimSpace(b.String()); s != "" {
		sentences = append(sentences, s)
	}
	return sentences
}

// segmenter picks out the words whose meaning the reader must write down.
type segmenter struct {
	t *tokenizer.Tokenizer
}

func newSegmenter() (*segmenter, error) {
	t, err := tokenizer.New(ipa.Dict(), tokenizer.OmitBosEos())
	if err != nil {
		return nil, err
	}
	return &segmenter{t: t}, nil
}

// lightVerbs are verbs too general to gloss on their own.
var lightVerbs = map[string]bool{"する": true, "ある": true, "いる": true, "なる": true, "れる": true, "られる": true, "せる": true, "させる": true}

// contentWords returns the sentence's content words in order, without
// duplicates. Runs of nouns (with a leading prefix) become one compound, so
// "出力品質改善方針" is glossed as a whole. Verbs and adjectives are listed in
// their dictionary form.
func (s *segmenter) contentWords(sentence string) []string {
	text := urlPattern.ReplaceAllString(inlineCode.ReplaceAllString(sentence, " "), " ")
	tokens := s.t.Tokenize(text)

	var words []string
	seen := map[string]bool{}
	add := func(w string) {
		w = strings.TrimSpace(w)
		if w == "" || seen[w] || !hasLetter(w) {
			return
		}
		seen[w] = true
		words = append(words, w)
	}

	var compound strings.Builder
	compoundHasHead := false
	flush := func() {
		if compoundHasHead {
			add(compound.String())
		}
		compound.Reset()
		compoundHasHead = false
	}

	for _, tok := range tokens {
		pos := tok.POS()
		major, sub := at(pos, 0), at(pos, 1)
		switch {
		case major == "接頭詞":
			compound.WriteString(tok.Surface)
		case major == "名詞" && sub != "非自立" && sub != "代名詞":
			compound.WriteString(tok.Surface)
			if sub != "数" && sub != "接尾" {
				compoundHasHead = true
			}
		default:
			flush()
			base, ok := tok.BaseForm()
			if !ok || base == "*" {
				base = tok.Surface
			}
			switch {
			case major == "動詞" && sub == "自立" && !lightVerbs[base]:
				add(base)
			case major == "形容詞" && sub == "自立":
				add(base)
			case major == "副詞":
				add(base)
			}
		}
	}
	flush()
	return words
}

func at(fields []string, i int) string {
	if i < len(fields) {
		return fields[i]
	}
	return ""
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}
