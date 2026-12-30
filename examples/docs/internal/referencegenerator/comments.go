package main

import (
	"go/doc"
	"go/doc/comment"
	"strings"
)

// commentBlocks splits a doc comment into paragraphs, headings, code
// blocks and lists.
func commentBlocks(documented *doc.Package, text string) []commentBlock {
	var blocks []commentBlock
	for _, parsed := range documented.Parser().Parse(text).Content {
		switch block := parsed.(type) {
		case *comment.Paragraph:
			blocks = append(blocks, commentBlock{kind: "paragraph", text: plainText(block.Text)})
		case *comment.Heading:
			blocks = append(blocks, commentBlock{kind: "heading", text: plainText(block.Text)})
		case *comment.Code:
			blocks = append(blocks, commentBlock{kind: "code", text: strings.TrimRight(block.Text, "\n")})
		case *comment.List:
			list := commentBlock{kind: "list"}
			for _, listItem := range block.Items {
				var parts []string
				for _, content := range listItem.Content {
					if paragraph, isParagraph := content.(*comment.Paragraph); isParagraph {
						parts = append(parts, plainText(paragraph.Text))
					}
				}
				list.items = append(list.items, strings.Join(parts, " "))
			}
			blocks = append(blocks, list)
		}
	}
	return blocks
}

// plainText flattens comment text to plain text.
func plainText(texts []comment.Text) string {
	var builder strings.Builder
	for _, text := range texts {
		switch text := text.(type) {
		case comment.Plain:
			builder.WriteString(string(text))
		case comment.Italic:
			builder.WriteString(string(text))
		case *comment.Link:
			builder.WriteString(plainText(text.Text))
		case *comment.DocLink:
			builder.WriteString(plainText(text.Text))
		}
	}
	return strings.Join(strings.Fields(builder.String()), " ")
}
