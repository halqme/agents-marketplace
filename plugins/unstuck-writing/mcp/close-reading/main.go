// Command close-reading is an MCP server that makes an agent read Japanese
// prose one sentence at a time. It splits the text into sentence and paragraph
// units, hands them out one by one, and accepts a unit only when the agent has
// written down what it means. The server checks the form of each judgment,
// never its content; the reading is the agent's.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const instructions = `Close reading for prose under review. Open a ledger for the text, then judge every unit the server hands you, in order, until none are left. Only then does the report come out.

A unit is judged by writing what it means before saying what is wrong with it: a plain restatement of each sentence with its omitted subject named, what each listed reference (これ, その方式, そう) stands for, and a meaning for each listed word; the point of each paragraph and how it follows from the one before. A restatement that comes out two ways, drifts from the text, or needs words the text does not have is the evidence of a problem; record it as an issue quoting the exact span.

Ledgers are saved as they are judged; opening the same text again resumes its ledger.

Judging is not editing. Do not rewrite the text while reading; use the report afterwards. With subagents, several readers may call close_reading_next on the same ledger; each gets a different unit.`

type openInput struct {
	Path string `json:"path,omitempty" jsonschema:"absolute path of the file to read"`
	Text string `json:"text,omitempty" jsonschema:"the text to read, when there is no file"`
}

type ledgerInput struct {
	Ledger string `json:"ledger" jsonschema:"the ledger id that close_reading_open returned"`
}

type judgeInput struct {
	Ledger string `json:"ledger" jsonschema:"the ledger id"`
	Unit   string `json:"unit" jsonschema:"the unit id, such as s3 or p2"`
	Judgment
}

type reportInput struct {
	Ledger string `json:"ledger" jsonschema:"the ledger id"`
	Full   bool   `json:"full,omitempty" jsonschema:"also include every paraphrase and word meaning"`
}

func text(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

func failure(s string) *mcp.CallToolResult {
	r := text(s)
	r.IsError = true
	return r
}

// handOut appends the next unit, or the instruction to report, to a message.
func handOut(l *ledger, b *strings.Builder) {
	fmt.Fprintf(b, "%s.\n\n", l.progress())
	if u := l.next(); u != nil {
		b.WriteString(u.render())
	} else {
		fmt.Fprintf(b, "Every unit is judged. Call close_reading_report with ledger %s.\n", l.ID)
	}
}

// version is the module version go install recorded, or "(devel)" for a
// local build.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}

// ledgerDir is where ledgers are saved, or "" to keep them in memory only.
func ledgerDir() string {
	if dir := os.Getenv("CLOSE_READING_DIR"); dir != "" {
		return dir
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(cache, "close-reading")
}

func main() {
	seg, err := newSegmenter()
	if err != nil {
		log.Fatalf("load dictionary: %v", err)
	}
	st := newStore(seg, ledgerDir())

	server := mcp.NewServer(&mcp.Implementation{Name: "close-reading", Version: version()}, &mcp.ServerOptions{Instructions: instructions})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "close_reading_open",
		Description: "Open a close-reading ledger for a text (a file path or the text itself). Splits it into sentence units and paragraph units and hands out the first unit. Fenced code is skipped. Opening a text that already has a ledger resumes it.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in openInput) (*mcp.CallToolResult, any, error) {
		source, body := in.Path, in.Text
		switch {
		case in.Path != "" && in.Text != "":
			return failure("give either path or text, not both"), nil, nil
		case in.Path != "":
			data, err := os.ReadFile(in.Path)
			if err != nil {
				return failure(err.Error()), nil, nil
			}
			body = string(data)
		case in.Text != "":
			source = "(text)"
		default:
			return failure("give path or text"), nil, nil
		}
		l, resumed, err := st.open(source, body)
		if err != nil {
			return failure(err.Error()), nil, nil
		}
		st.mu.Lock()
		defer st.mu.Unlock()
		var b strings.Builder
		fmt.Fprintf(&b, "ledger: %s", l.ID)
		if resumed {
			b.WriteString(" (resumed)")
		}
		b.WriteString("\n")
		handOut(l, &b)
		return text(b.String()), nil, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "close_reading_next",
		Description: "Hand out the next unit nobody has been given yet. Use it to resume, or from a parallel reader. close_reading_open and close_reading_judge already hand out the next unit, so a single reader does not need this.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in ledgerInput) (*mcp.CallToolResult, any, error) {
		st.mu.Lock()
		defer st.mu.Unlock()
		l, err := st.get(in.Ledger)
		if err != nil {
			return failure(err.Error()), nil, nil
		}
		var b strings.Builder
		handOut(l, &b)
		return text(b.String()), nil, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name: "close_reading_judge",
		Description: `Record your reading of a unit and receive the next one.
Sentence unit: paraphrase = the sentence restated in plain words, omitted subjects and objects written out; subject = who or what the main predicate is about; referents = what every listed reference stands for; words = a meaning for every listed word, as used in this sentence.
Paragraph unit: paraphrase = the paragraph's point in one sentence; link = how it follows from the previous paragraph.
issues = what a reader would misread or fail to recover, each quoting the exact span. Leave issues empty when the unit reads well.
A judgment with a missing subject, reference, or word, a copied paraphrase, or a quote not in the text is rejected with the reasons. Judging a unit again replaces the earlier judgment.`,
	}, func(_ context.Context, _ *mcp.CallToolRequest, in judgeInput) (*mcp.CallToolResult, any, error) {
		st.mu.Lock()
		defer st.mu.Unlock()
		l, err := st.get(in.Ledger)
		if err != nil {
			return failure(err.Error()), nil, nil
		}
		u, ok := l.byID[in.Unit]
		if !ok {
			return failure(fmt.Sprintf("ledger %s has no unit %q", l.ID, in.Unit)), nil, nil
		}
		if problems := l.validate(u, in.Judgment); len(problems) > 0 {
			return failure(fmt.Sprintf("judgment for %s rejected:\n- %s\n\n%s", u.ID, strings.Join(problems, "\n- "), u.render())), nil, nil
		}
		j := in.Judgment
		previous := u.Judgment
		u.Judgment = &j
		if err := st.save(l); err != nil {
			u.Judgment = previous
			return failure(fmt.Sprintf("could not save the ledger: %v", err)), nil, nil
		}
		var b strings.Builder
		fmt.Fprintf(&b, "recorded %s. ", u.ID)
		handOut(l, &b)
		return text(b.String()), nil, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "close_reading_report",
		Description: "Return the findings once every unit is judged: each paragraph's point and link, and every issue in text order. Refuses while units are pending and lists them.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in reportInput) (*mcp.CallToolResult, any, error) {
		st.mu.Lock()
		defer st.mu.Unlock()
		l, err := st.get(in.Ledger)
		if err != nil {
			return failure(err.Error()), nil, nil
		}
		if pending := l.pending(); len(pending) > 0 {
			ids := make([]string, 0, len(pending))
			for _, u := range pending {
				ids = append(ids, u.ID)
			}
			return failure(fmt.Sprintf("%s. Not judged yet: %s", l.progress(), strings.Join(ids, ", "))), nil, nil
		}
		return text(l.report(in.Full)), nil, nil
	})

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
