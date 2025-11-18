package main

import (
	"fmt"
	"os"
	"strings"
)

type MarkdownBuilder struct {
	content strings.Builder
}

func NewMarkdown() *MarkdownBuilder {
	return &MarkdownBuilder{}
}

func (mb *MarkdownBuilder) H1(text string) *MarkdownBuilder {
	mb.content.WriteString("# " + text + "\n\n")
	return mb
}

func (mb *MarkdownBuilder) H2(text string) *MarkdownBuilder {
	mb.content.WriteString("## " + text + "\n\n")
	return mb
}

func (mb *MarkdownBuilder) H3(text string) *MarkdownBuilder {
	mb.content.WriteString("### " + text + "\n\n")
	return mb
}

func (mb *MarkdownBuilder) Text(text string) *MarkdownBuilder {
	mb.content.WriteString(text + "\n\n")
	return mb
}

func (mb *MarkdownBuilder) Bold(text string) *MarkdownBuilder {
	mb.content.WriteString("**" + text + "**\n\n")
	return mb
}

func (mb *MarkdownBuilder) Link(text, url string) *MarkdownBuilder {
	mb.content.WriteString(fmt.Sprintf("[%s](%s)\n\n", text, url))
	return mb
}

func (mb *MarkdownBuilder) Code(code string) *MarkdownBuilder {
	mb.content.WriteString("```\n" + code + "\n```\n\n")
	return mb
}

func (mb *MarkdownBuilder) CodeBlock(language, code string) *MarkdownBuilder {
	mb.content.WriteString(fmt.Sprintf("```%s\n%s\n```\n\n", language, code))
	return mb
}

func (mb *MarkdownBuilder) List(items []string) *MarkdownBuilder {
	for _, item := range items {
		mb.content.WriteString("- " + item + "\n")
	}
	mb.content.WriteString("\n")
	return mb
}

func (mb *MarkdownBuilder) OrderedList(items []string) *MarkdownBuilder {
	for i, item := range items {
		mb.content.WriteString(fmt.Sprintf("%d. %s\n", i+1, item))
	}
	mb.content.WriteString("\n")
	return mb
}

func (mb *MarkdownBuilder) Quote(text string) *MarkdownBuilder {
	mb.content.WriteString("> " + text + "\n\n")
	return mb
}

func (mb *MarkdownBuilder) HR() *MarkdownBuilder {
	mb.content.WriteString("---\n\n")
	return mb
}

func (mb *MarkdownBuilder) Table(headers []string, rows [][]string) *MarkdownBuilder {
	// Header
	mb.content.WriteString("| " + strings.Join(headers, " | ") + " |\n")

	// Separator
	sep := make([]string, len(headers))
	for i := range sep {
		sep[i] = "---"
	}
	mb.content.WriteString("| " + strings.Join(sep, " | ") + " |\n")

	// Rows
	for _, row := range rows {
		mb.content.WriteString("| " + strings.Join(row, " | ") + " |\n")
	}
	mb.content.WriteString("\n")
	return mb
}

func (mb *MarkdownBuilder) Warning(text string) *MarkdownBuilder {
	mb.content.WriteString("⚠️ **WARNING:** " + text + "\n\n")
	return mb
}

func (mb *MarkdownBuilder) Info(text string) *MarkdownBuilder {
	mb.content.WriteString("ℹ️ **Info:** " + text + "\n\n")
	return mb
}

func (mb *MarkdownBuilder) String() string {
	return mb.content.String()
}

func (mb *MarkdownBuilder) SaveToFile(filename string) error {
	return os.WriteFile(filename, []byte(mb.String()), 0644)
}
