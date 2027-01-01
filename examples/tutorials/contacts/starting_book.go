package contacts

import (
	"fmt"
	"strings"
)

// plainLetters writes accented letters without their accents, for email
// addresses.
var plainLetters = strings.NewReplacer("á", "a", "í", "i")

// startingBook fills a book with a contact for each first name, each with
// an address and a number made from it, so there are pages to go through.
func startingBook() *AddressBook {
	started := &AddressBook{}
	first := []string{"Amara", "Bruno", "Chen", "Dalia", "Emeka", "Farah", "Gustav", "Hana", "Ines", "Jonas",
		"Kemal", "Lucía", "Mateo", "Nadia", "Oskar", "Priya", "Quentin", "Rosa", "Sami", "Tomás",
		"Uma", "Viktor", "Wen", "Ximena", "Yusuf", "Zofia", "Aiko", "Bilal", "Cleo", "Dev"}
	last := []string{"Okafor", "Lindqvist", "Haddad", "Moreau", "Tanaka", "Silva", "Kowalski", "Nguyen", "Brennan", "Sato"}
	for index, name := range first {
		surname := last[index%len(last)]
		started.Add(Contact{
			Name:  name + " " + surname,
			Email: plainLetters.Replace(strings.ToLower(name+"."+surname)) + "@example.com",
			Phone: fmt.Sprintf("+44 20 7946 %04d", 1000+index*37),
		})
	}
	return started
}
