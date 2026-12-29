package component

const serverProgram = `package main

import "github.com/raitucarp/gomix"

// main serves one page on port 8080.
func main() {
	page := Page(H1(Text("Hello, gomix")))
	Serve(page, ":8080")
}`

func init() {
	Register(ComponentPage{
		Name:        "CodeBlock",
		Summary:     "A block of source code, highlighted on the server, with an optional title, line numbers and copy button.",
		AlsoKnownAs: []string{"Code snippet", "Syntax highlighter", "Pre"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCodeBlock),
			Demonstrate("With a title and copy button", codeBlockWithTitle),
			Demonstrate("Line numbers and highlighted lines", codeBlockWithLineNumbers),
			Demonstrate("Floating copy button", codeBlockFloatingCopy),
			Demonstrate("Languages", codeBlockLanguages),
			Demonstrate("Variants", codeBlockVariants),
			Demonstrate("Sizes", codeBlockSizes),
			Demonstrate("Wrapped lines", codeBlockWrapped),
		},
		Parts: []AnatomyPart{
			Anatomy("CodeBlock", "div", "Holds the block; data-language names the language."),
			Anatomy("header", "div", "Shown with a title: the title and the copy button."),
			Anatomy("title", "span", "The title, such as a file name."),
			Anatomy("copy-trigger", "button", "Copies the code; floats over the code's corner without a title."),
			Anatomy("content", "pre", "The code, scrollable and focusable."),
			Anatomy("code", "code", "One line element per line, each with its number and tokens."),
			Anatomy("copy-status", "span", "A status region announcing that the code was copied."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the copy button, then to the code."),
			Keystroke("Enter, Space", "Copies the code when the copy button has focus."),
			Keystroke("Arrow Left, Arrow Right", "Scrolls long lines when the code has focus."),
		},
		Accessibility: []string{
			"Highlighting is done on the server with semantic colour tokens, so it follows light and dark mode and needs no script.",
			"Line numbers are hidden from assistive technology and left out of selections and copies.",
			"The copy button has an accessible label, and a status region announces when the code is copied.",
			"The code is focusable, so keyboard users can scroll lines wider than the block.",
		},
	})
}

func basicCodeBlock() IsComponent {
	return CodeBlock(serverProgram).LanguageGo()
}

func codeBlockWithTitle() IsComponent {
	return CodeBlock(serverProgram).LanguageGo().Title("main.go").CopyButton()
}

func codeBlockWithLineNumbers() IsComponent {
	return CodeBlock(serverProgram).LanguageGo().Title("main.go").LineNumbers().HighlightLines(7, 8).CopyButton()
}

func codeBlockFloatingCopy() IsComponent {
	return CodeBlock("go run github.com/raitucarp/gomix/cmd/gomix alias").LanguageShell().CopyButton()
}

func codeBlockLanguages() IsComponent {
	return Div(
		CodeBlock(`def greet(name: str) -> str:
    # Say hello.
    return f"Hello, {name}!" * 2`).LanguagePython().Title("greet.py"),
		CodeBlock(`site:
  title: gomix
  static: true # one file per route
  port: 8080`).LanguageYaml().Title("site.yaml"),
		CodeBlock(`{"name": "gomix", "version": 1, "static": true}`).LanguageJson().Title("site.json"),
		CodeBlock(`go run . -ssg && ls dist | wc -l`).LanguageShell(),
		CodeBlock(`SELECT name, count(*) FROM pages WHERE static = true GROUP BY name;`).LanguageSql(),
		CodeBlock(`-	Serve(page)
+	Serve(page, ":8080")`).LanguageDiff().Title("main.go"),
	).Element().Style(CssGrid(), Gap(4))
}

func codeBlockVariants() IsComponent {
	return Div(
		CodeBlock(`fmt.Println("subtle")`).LanguageGo().VariantSubtle(),
		CodeBlock(`fmt.Println("outline")`).LanguageGo().VariantOutline(),
		CodeBlock(`fmt.Println("plain")`).LanguageGo().VariantPlain(),
	).Element().Style(CssGrid(), Gap(4))
}

func codeBlockSizes() IsComponent {
	return Div(
		CodeBlock(`size := "small"`).LanguageGo().SizeSmall(),
		CodeBlock(`size := "medium"`).LanguageGo().SizeMedium(),
		CodeBlock(`size := "large"`).LanguageGo().SizeLarge(),
	).Element().Style(CssGrid(), Gap(4))
}

func codeBlockWrapped() IsComponent {
	return CodeBlock(`// WrapLines wraps long lines instead of scrolling them sideways, which suits prose-like code such as long comments and log output.
message := "This line is long enough to wrap inside the block rather than scroll past its edge."`).LanguageGo().WrapLines().LineNumbers()
}
