package shortener

// ShortenForm is the form as it looks after submission, for showing it
// elsewhere, as the documentation does.
func ShortenForm(submission Submission) IsComponent {
	return shortenForm(submission)
}

// ResultCard is the card that shows link, made at address.
func ResultCard(address string, link ShortLink) IsComponent {
	return resultCard(address, link)
}
