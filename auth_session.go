package gomix

// UserID names a signed-in user: whatever the app knows its users by, such
// as an account's handle or its number written as text. Keep it short, as
// it lives in the session.
type UserID string

// signedInUser is where the session keeps who is signed in.
var signedInUser = NewSessionKey[UserID]("gomix-user")

// SignIn signs user in for the session of from's request, after the app
// has checked who they are, such as with PasswordHash.Matches. The session
// is renewed, so a token someone saw before signing in no longer reaches
// it. Needs Sessions.
//
//	if account, found := accounts.Find(handle); found && account.Password.Matches(password) {
//		SignIn(page, UserID(account.Handle))
//	}
func SignIn(from requested, user UserID) {
	session := SessionOf(from)
	session.Renew()
	signedInUser.PutIn(session, user)
}

// SignOut signs whoever is signed in out, and ends their session, so
// nothing of it is left for the next person at the browser.
func SignOut(from requested) {
	SessionOf(from).Destroy()
}

// SignedInUser is who is signed in for the session of from's request, and
// whether anyone is.
func SignedInUser(from requested) (UserID, bool) {
	return signedInUser.Get(from)
}
