---
name: close-reading
description: Read a Japanese text one sentence at a time with the close-reading MCP server, writing down what every sentence, word, and paragraph means, and report where a reader would fail to recover the meaning. Run only when the user invokes it.
disable-model-invocation: true
argument-hint: <file path> [what to do after reading]
---

# 一文ずつ読む

利用者が指定したファイル（または本文）を、目に付いた箇所や検索で見つけた箇所だけでなく、全文を一文ずつ読む。読むには close-reading の MCP ツールを使う。ツールの一覧に見当たらなければ、ツール検索で `close_reading` を探してから使う。探しても見つからなければ、読み始めずにそのことを利用者に伝え、`go install github.com/halqme/halqme-plugins/plugins/unstuck-writing/mcp/close-reading@latest` でサーバーを入れてからクライアントを再起動するよう案内する。

## 手順

1. `close_reading_open` に対象のファイルのパスを渡して、台帳を作る。ファイルでなく本文が渡された場合は、`text` に渡す。
2. 渡される単位を、残りがなくなるまで `close_reading_judge` で判定する。
   - **文**：平易な言い換え、述語の主語、挙げられた指示語（「それ」「この方式」「そう」など）ごとの指す内容、挙げられた語ごとの「この文での意味」を書く。言い換えでは、省かれた主語や目的語と指示語を、本文から復元して書き出す。復元できなければ、それを指摘にする。
   - **段落**：要旨を1文で書き、前の段落からどうつながるかを書く。
   - 言い換えが二通りに割れる、原文とずれる、原文にない語を補わないと書けない、といった箇所を、本文を引用して指摘する。そうした箇所が、読み手が意味を復元しにくい箇所である。何を指摘するかは、`natural-japanese-writing` の「日本語の文構造と復元可能性」と「語彙・専門性・翻訳」に従う。
   - 問題がなければ、指摘は空でよい。指摘を作るために粗を探さない。
3. 全単位を判定したら、`close_reading_report` で報告を受け取る。

台帳は判定のたびに保存される。途中で止まったら、同じ対象で `close_reading_open` を呼べば続きから再開する。

読んでいる間は文章を直さない。長い文章は、サブエージェントに分担させてよい。各サブエージェントは同じ台帳で `close_reading_next` を呼び、別々の単位を受け取る。

## 読んだ後

報告の指摘を、段落の要旨とともに利用者に示す。

対象と一緒に推敲や翻訳などの依頼があれば、報告を受け取った後でそれを行う。そのとき、指摘ごとに `natural-japanese-writing` の「優先順位」と「過剰修正を避ける」に照らして直すかを決め、すべての指摘を機械的に反映しない。依頼がなければ、文章は直さない。
