package contacts

// SampleResults are the second page of a search for "an" in a fresh book,
// for the documentation.
func SampleResults() IsComponent {
	address := ContactsAddress{Query: "a", Page: 2}
	return Results(address, startingBook().Search(address.Query))
}

// SampleCard is a contact's card.
func SampleCard() IsComponent {
	return ContactCard(Contact{Number: 1, Name: "Amara Okafor", Email: "amara.okafor@example.com", Phone: "+44 20 7946 1000"})
}
