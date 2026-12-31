package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/raitucarp/gomix/cmd/gomix/internal/messages"
	"github.com/raitucarp/gomix/i18n"
)

func runMessages(args []string) {
	exit("messages", messagesCommand(".", args, os.Stdout, os.Stderr))
}

// messagesCommand runs gomix messages in dir: it checks the catalog,
// writes the file there, prints a requested file to stdout and reports to
// stderr.
func messagesCommand(dir string, args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("messages", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprint(flags.Output(), `Usage: gomix messages [flags]

Generates the typed messages of the current package from its catalog: a
folder with one JSON file per language, named by its tag (en.json,
id.json, pt-BR.json). It checks every file as the program will, then
writes a value with one method per message of the source language's file,
each taking the message's placeholders as parameters and returning an
i18n.Phrase:

	{"PageOf": "Page {page:number} of {total:number}"}

	Messages.PageOf(2, 9)

Keep the command next to the code:

	//go:generate go run github.com/raitucarp/gomix/cmd/gomix messages

Flags:
`)
		flags.PrintDefaults()
	}
	folder := flags.String("folder", "messages", "the folder holding the catalog's JSON files")
	source := flags.String("source", string(i18n.English), "the source language, whose file has every message")
	name := flags.String("name", "Messages", "the name of the value whose methods are the messages")
	output := flags.String("o", "messages.go", "output file name")
	dry := flags.Bool("n", false, "print the file instead of writing it")
	if err := flags.Parse(args); err != nil {
		return usageError{err}
	}

	packageName, importPath, err := messages.PackageOf(dir, *output)
	if err != nil {
		return err
	}
	settings := messages.Settings{Package: packageName, ImportPath: importPath, Folder: *folder, Source: i18n.Language(*source), Name: *name}
	catalog, err := messages.Load(dir, settings)
	if err != nil {
		return err
	}
	written, err := messages.Render(settings, catalog)
	if err != nil {
		return err
	}
	if *dry {
		_, err = stdout.Write(written)
		return err
	}
	path := filepath.Join(dir, *output)
	if err := os.WriteFile(path, written, 0o644); err != nil {
		return err
	}
	// The path never comes right before a colon: CI problem matchers read
	// "file.go: message" as an error in that file.
	fmt.Fprintf(stderr, "wrote %s in %s to %s\n", counted(len(catalog.Keys()), "message"), counted(len(catalog.Languages()), "language"), path)
	return nil
}

// counted writes a count with its noun: 1 language, 40 languages.
func counted(count int, noun string) string {
	if count == 1 {
		return fmt.Sprintf("%d %s", count, noun)
	}
	return fmt.Sprintf("%d %ss", count, noun)
}
