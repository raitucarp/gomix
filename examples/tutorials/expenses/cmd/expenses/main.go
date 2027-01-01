// Command expenses serves the expense tracker on port 3000. It has no
// static build: recording an expense needs the server.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/expenses -tidy=false

func main() {
	App(
		Name("Pocket ledger"),
		Features(Logger()),
		Web(Routes()...),
		Port(3000),
	)
}
