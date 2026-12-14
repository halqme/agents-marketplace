package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestSplitSentencesKeepsQuotedEndings(t *testing.T) {
	got := splitSentences("彼は「もう帰る。」と言った。本当に？　嘘だろ！？")
	want := []string{"彼は「もう帰る。」と言った。", "本当に？", "嘘だろ！？"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSplitSentencesEnglish(t *testing.T) {
	got := splitSentences("The agent reads it. Then it writes, e.g. a gloss. 次は v1.2 の版。")
	want := []string{"The agent reads it.", "Then it writes, e.g. a gloss.", "次は v1.2 の版。"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSplitParagraphs(t *testing.T) {
	text := "# 見出し\n\n一行目の文は\n折り返されている。次の文。\n\n- 項目その一\n- 項目その二\n\n```go\nfmt.Println(\"skip。\")\n```\n\n| 列 | 値 |\n| -- | -- |\n| 速度 | 速い |\n"
	var got [][]string
	for _, blocks := range splitParagraphs(text) {
		var texts []string
		for _, b := range blocks {
			texts = append(texts, b.text)
		}
		got = append(got, texts)
	}
	want := [][]string{
		{"見出し"},
		{"一行目の文は折り返されている。次の文。"},
		{"項目その一", "項目その二"},
		{"列 | 値", "速度 | 速い"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func testSegmenter(t *testing.T) *segmenter {
	t.Helper()
	seg, err := newSegmenter()
	if err != nil {
		t.Fatal(err)
	}
	return seg
}

func TestContentWords(t *testing.T) {
	seg := testSegmenter(t)
	got := seg.analyze("出力品質改善方針の検討で、チェーン上のすべてのホップにシグナルを伝播させる。").words
	// Noun runs, suffixes included, are glossed as one compound.
	for _, w := range []string{"出力品質改善方針", "検討", "チェーン上", "ホップ", "シグナル", "伝播"} {
		if !contains(got, w) {
			t.Errorf("missing %q in %q", w, got)
		}
	}
	for _, w := range []string{"の", "を", "させる"} {
		if contains(got, w) {
			t.Errorf("unexpected %q in %q", w, got)
		}
	}
}

func TestContentWordsSkipsCodeAndURLs(t *testing.T) {
	seg := testSegmenter(t)
	got := seg.analyze("`fetchUser` を https://example.com から呼び出す。").words
	if strings.Contains(strings.Join(got, ","), "fetch") || strings.Contains(strings.Join(got, ","), "example") {
		t.Errorf("code or URL leaked into %q", got)
	}
	if !contains(got, "呼び出す") {
		t.Errorf("missing 呼び出す in %q", got)
	}
}

func TestReferences(t *testing.T) {
	seg := testSegmenter(t)
	a := seg.analyze("それを使うと、この方式ではそのためにこう書く。後者はすでにとても多い。")
	want := []string{"それ", "この方式", "そのため", "こう", "後者"}
	if !reflect.DeepEqual(a.refs, want) {
		t.Errorf("refs: got %q, want %q", a.refs, want)
	}
	for _, w := range []string{"方式", "すでに", "とても", "後者"} {
		if contains(a.words, w) {
			t.Errorf("unexpected word %q in %q", w, a.words)
		}
	}
}

func TestEnglishTermsAndSentences(t *testing.T) {
	seg := testSegmenter(t)
	if a := seg.analyze("Close reading MCP server を使う。"); !contains(a.words, "Close reading MCP server") {
		t.Errorf("English term split up: %q", a.words)
	}
	if a := seg.analyze("The agent writes it."); len(a.words)+len(a.refs) > 0 {
		t.Errorf("English sentence asked for %q %q", a.words, a.refs)
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func openTest(t *testing.T, text string) *ledger {
	t.Helper()
	l, _, err := newStore(testSegmenter(t), "").open("(test)", text)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestOpenOrdersSentencesBeforeTheirParagraph(t *testing.T) {
	l := openTest(t, "一つ目の文。二つ目の文。\n\n三つ目だけの段落。")
	var ids []string
	for _, u := range l.Units {
		ids = append(ids, u.ID)
	}
	want := []string{"s1", "s2", "p1", "s3"}
	if !reflect.DeepEqual(ids, want) {
		t.Errorf("got %v, want %v", ids, want)
	}
}

func TestNextHandsOutEachUnitOnceThenRepeatsPending(t *testing.T) {
	l := openTest(t, "一つ目の文。二つ目の文。")
	first, second, third := l.next(), l.next(), l.next()
	if first.ID != "s1" || second.ID != "s2" || third.ID != "p1" {
		t.Fatalf("got %s %s %s", first.ID, second.ID, third.ID)
	}
	if again := l.next(); again.ID != "s1" {
		t.Errorf("after all handed out, got %s, want earliest pending s1", again.ID)
	}
}

func referents(u *unit) []Referent {
	var out []Referent
	for _, r := range u.Refs {
		out = append(out, Referent{Ref: r, RefersTo: r + "が指すもの"})
	}
	return out
}

func meanings(u *unit) []WordMeaning {
	var out []WordMeaning
	for _, w := range u.Words {
		out = append(out, WordMeaning{Word: w, Meaning: w + "という意味の語"})
	}
	return out
}

func TestValidate(t *testing.T) {
	l := openTest(t, "システムが負荷を検知する。管理者に通知が届く。\n\n次の段落の文。それを受けて動く。")
	s1, s4, p2 := l.byID["s1"], l.byID["s4"], l.byID["p2"]
	good := Judgment{Paraphrase: "仕組みが重さに気づく", Subject: "システム", Words: meanings(s1)}
	s4good := Judgment{Paraphrase: "前の文の内容に応じて動く", Subject: "システム", Words: meanings(s4), Referents: referents(s4)}

	tests := []struct {
		name string
		u    *unit
		j    Judgment
		want string // substring of a problem; "" means accepted
	}{
		{"accepted", s1, good, ""},
		{"empty paraphrase", s1, Judgment{Subject: "システム", Words: meanings(s1)}, "paraphrase is empty"},
		{"copied paraphrase", s1, Judgment{Paraphrase: "システムが負荷を検知する", Subject: "システム", Words: meanings(s1)}, "copies the text"},
		{"missing subject", s1, Judgment{Paraphrase: good.Paraphrase, Words: meanings(s1)}, "subject is empty"},
		{"reference accepted", s4, s4good, ""},
		{"missing referent", s4, Judgment{Paraphrase: s4good.Paraphrase, Subject: "システム", Words: meanings(s4)}, `no referent for "それ"`},
		{"echoed referent", s4, Judgment{Paraphrase: s4good.Paraphrase, Subject: "システム", Words: meanings(s4), Referents: []Referent{{Ref: "それ", RefersTo: "それ"}}}, "only repeats it"},
		{"missing word", s1, Judgment{Paraphrase: good.Paraphrase, Subject: good.Subject, Words: meanings(s1)[1:]}, "no meaning for"},
		{"echoed meaning", s1, Judgment{Paraphrase: good.Paraphrase, Subject: good.Subject, Words: append(meanings(s1)[1:], WordMeaning{Word: s1.Words[0], Meaning: s1.Words[0]})}, "only repeats it"},
		{"extra word", s1, Judgment{Paraphrase: good.Paraphrase, Subject: good.Subject, Words: append(meanings(s1), WordMeaning{Word: "架空", Meaning: "ないもの"})}, "not one of this unit's words"},
		{"quote not in text", s1, Judgment{Paraphrase: good.Paraphrase, Subject: good.Subject, Words: meanings(s1), Issues: []Issue{{Quote: "存在しない", Problem: "x"}}}, "not in the unit's text"},
		{"issue without problem", s1, Judgment{Paraphrase: good.Paraphrase, Subject: good.Subject, Words: meanings(s1), Issues: []Issue{{Quote: "負荷"}}}, "has no problem"},
		{"second paragraph needs link", p2, Judgment{Paraphrase: "段落の要旨"}, "link is empty"},
		{"paragraph accepted", p2, Judgment{Paraphrase: "段落の要旨", Link: "前の段落を受けて続ける"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			problems := strings.Join(l.validate(tt.u, tt.j), "\n")
			if tt.want == "" && problems != "" {
				t.Errorf("rejected: %s", problems)
			}
			if tt.want != "" && !strings.Contains(problems, tt.want) {
				t.Errorf("problems %q do not mention %q", problems, tt.want)
			}
		})
	}
}

func TestReportListsIssuesInOrder(t *testing.T) {
	l := openTest(t, "負荷を検知する。通知が届く。")
	for _, u := range l.Units {
		j := Judgment{Paraphrase: "言い換え", Words: meanings(u)}
		if u.Kind == sentenceUnit {
			j.Subject = "システム"
		}
		if u.ID == "s2" {
			j.Issues = []Issue{{Quote: "通知", Problem: "誰への通知か分からない", Suggestion: "管理者への通知"}}
		}
		if problems := l.validate(u, j); len(problems) > 0 {
			t.Fatalf("%s: %v", u.ID, problems)
		}
		u.Judgment = &j
	}
	got := l.report(false)
	if !strings.Contains(got, "- [s2] 「通知」: 誰への通知か分からない → 管理者への通知") {
		t.Errorf("issue missing from report:\n%s", got)
	}
	if !strings.Contains(got, "3 units, 1 issues.") {
		t.Errorf("summary missing from report:\n%s", got)
	}
}

func TestReopenResumesSavedLedger(t *testing.T) {
	dir, seg := t.TempDir(), testSegmenter(t)
	text := "負荷を検知する。通知が届く。"
	l, resumed, err := newStore(seg, dir).open("a.md", text)
	if err != nil || resumed {
		t.Fatalf("open: resumed=%v err=%v", resumed, err)
	}
	st := newStore(seg, dir)
	u := l.byID["s1"]
	u.Judgment = &Judgment{Paraphrase: "重さに気づく", Subject: "システム", Words: meanings(u)}
	if err := st.save(l); err != nil {
		t.Fatal(err)
	}

	// A new store stands in for a restarted server.
	again, resumed, err := newStore(seg, dir).open("a.md", text)
	if err != nil || !resumed || again.ID != l.ID {
		t.Fatalf("reopen: id=%s resumed=%v err=%v", again.ID, resumed, err)
	}
	if again.byID["s1"].Judgment == nil || again.byID["s2"].Judgment != nil {
		t.Errorf("judgments not restored: %v", again.progress())
	}
	if other, _, _ := newStore(seg, dir).open("a.md", text+"追記。"); other.ID == l.ID {
		t.Errorf("changed text reused ledger %s", l.ID)
	}
}
