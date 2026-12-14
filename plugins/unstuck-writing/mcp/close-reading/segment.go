package main

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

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
	enders  = map[rune]bool{'。': true, '！': true, '？': true, '!': true, '?': true, '．': true}
	// abbreviations end in a period that does not end the sentence.
	abbreviations = []string{"e.g.", "i.e.", "etc.", "vs.", "cf.", "Mr.", "Ms.", "Dr.", "No.", "Fig."}
)

// splitSentences splits a block at sentence-ending punctuation that is not
// inside brackets or quotes, so 「〜。」 stays in its sentence. A period ends a
// sentence only before a space and a capital or non-ASCII letter, or at the
// end, so "v1.2" and "e.g. this" stay whole.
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
		if len(stack) > 0 {
			continue
		}
		if r == '.' {
			if !endsEnglishSentence(runes, i, b.String()) {
				continue
			}
		} else if !enders[r] {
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

// endsEnglishSentence reports whether the period at runes[i] ends a sentence.
func endsEnglishSentence(runes []rune, i int, sofar string) bool {
	if i == 0 || !(unicode.IsLetter(runes[i-1]) || unicode.IsDigit(runes[i-1]) || strings.ContainsRune(`)"'`, runes[i-1])) {
		return false
	}
	for _, a := range abbreviations {
		if before, ok := strings.CutSuffix(sofar, a); ok {
			if r, _ := utf8.DecodeLastRuneInString(before); !unicode.IsLetter(r) {
				return false
			}
		}
	}
	j := i + 1
	if j == len(runes) {
		return true
	}
	if !unicode.IsSpace(runes[j]) {
		return false
	}
	for j < len(runes) && unicode.IsSpace(runes[j]) {
		j++
	}
	return j == len(runes) || unicode.IsUpper(runes[j]) || runes[j] > unicode.MaxASCII
}

// segmenter picks out the words whose meaning the reader must write down and
// the references the reader must resolve.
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

// Demonstratives and anaphoric nouns point back (or ahead) to something the
// reader must recover. IPA tags この/その as 連体詞 and こう/そう as 副詞, so
// they are listed by surface; pronouns are found by their tag.
var (
	demonstrativeDeterminers = map[string]bool{
		"この": true, "その": true, "あの": true,
		"こういう": true, "そういう": true, "ああいう": true,
		"こうした": true, "そうした": true, "ああした": true,
		"こんな": true, "そんな": true, "あんな": true,
	}
	demonstrativeAdverbs = map[string]bool{"こう": true, "そう": true, "ああ": true, "こうして": true, "そうして": true}
	anaphoricNouns       = map[string]bool{"前者": true, "後者": true, "上記": true, "前述": true, "後述": true, "同様": true}
)

// analysis is what a sentence asks of the reader.
type analysis struct {
	// words are content words to gloss, in order, without duplicates. Runs of
	// nouns (with a leading prefix) become one compound, so "出力品質改善方針"
	// is glossed as a whole. Verbs and adjectives are in their dictionary form.
	// Adverbs are left out: their meaning rarely depends on the sentence.
	words []string
	// refs are demonstratives, pronouns, and anaphoric nouns, each to be
	// resolved to what it stands for. A determiner takes the nouns after it,
	// so "その方式" and "そのため" are each one reference.
	refs []string
}

func (s *segmenter) analyze(sentence string) analysis {
	var a analysis
	if !hasJapanese(sentence) {
		// An English sentence is checked through its paraphrase alone.
		return a
	}
	text := urlPattern.ReplaceAllString(inlineCode.ReplaceAllString(sentence, " "), " ")
	tokens := s.t.Tokenize(text)

	seenWord, seenRef := map[string]bool{}, map[string]bool{}
	addWord := func(w string) {
		w = strings.TrimSpace(w)
		if w != "" && !seenWord[w] && hasLetter(w) {
			seenWord[w] = true
			a.words = append(a.words, w)
		}
	}
	addRef := func(r string) {
		r = strings.TrimSpace(r)
		if r != "" && !seenRef[r] {
			seenRef[r] = true
			a.refs = append(a.refs, r)
		}
	}

	var compound strings.Builder
	compoundHasHead := false
	inRef := false // the compound began with a demonstrative determiner
	flush := func() {
		switch {
		case inRef:
			addRef(compound.String())
		case compoundHasHead:
			if anaphoricNouns[compound.String()] {
				addRef(compound.String())
			} else {
				addWord(compound.String())
			}
		}
		compound.Reset()
		compoundHasHead = false
		inRef = false
	}

	for i, tok := range tokens {
		pos := tok.POS()
		major, sub := at(pos, 0), at(pos, 1)
		switch {
		case major == "連体詞" && demonstrativeDeterminers[tok.Surface]:
			flush()
			compound.WriteString(tok.Surface)
			inRef = true
		case major == "名詞" && sub == "代名詞":
			flush()
			addRef(tok.Surface)
		case inRef && major == "名詞":
			// "その" takes the nouns after it, 非自立 ones such as ため included.
			compound.WriteString(tok.Surface)
		case major == "接頭詞":
			compound.WriteString(tok.Surface)
		case major == "名詞" && sub != "非自立":
			compound.WriteString(tok.Surface)
			if sub != "数" && sub != "接尾" {
				compoundHasHead = true
			}
		case tok.Surface == " " && compoundHasHead && isASCIIWord(compound.String()) && i+1 < len(tokens) && isASCIIWord(tokens[i+1].Surface):
			// "MCP server" in Japanese prose is one term.
			compound.WriteString(" ")
		default:
			flush()
			base, ok := tok.BaseForm()
			if !ok || base == "*" {
				base = tok.Surface
			}
			switch {
			case major == "副詞" && demonstrativeAdverbs[tok.Surface]:
				addRef(tok.Surface)
			case major == "動詞" && sub == "自立" && !lightVerbs[base]:
				addWord(base)
			case major == "形容詞" && sub == "自立":
				addWord(base)
			}
		}
	}
	flush()
	return a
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

// isASCIIWord reports whether s ends in an ASCII letter or digit and has no
// Japanese, so it can join an English multi-word term.
func isASCIIWord(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r >= unicode.MaxASCII {
			return false
		}
	}
	r := []rune(s)
	return isASCIIAlnum(r[len(r)-1])
}

// hasJapanese reports whether s has any kana or kanji.
func hasJapanese(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) {
			return true
		}
	}
	return false
}
