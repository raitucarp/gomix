package microblog

import (
	"errors"
	"sync"
)

// Account is someone who posts: a handle, which is their address and
// never changes, the name they go by, and their password.
type Account struct {
	Handle, Name string
	password     Password
}

// errHandleTaken refuses a handle someone already has.
var errHandleTaken = errors.New("that handle is taken")

// Directory holds every account, behind a mutex.
type Directory struct {
	mutex    sync.Mutex
	accounts map[string]Account
}

// NewDirectory is an empty directory.
func NewDirectory() *Directory {
	return &Directory{accounts: map[string]Account{}}
}

// Register opens an account, unless the handle is taken.
func (directory *Directory) Register(handle, name, password string) (Account, error) {
	kept := newPassword(password)
	directory.mutex.Lock()
	defer directory.mutex.Unlock()
	if _, taken := directory.accounts[handle]; taken {
		return Account{}, errHandleTaken
	}
	account := Account{Handle: handle, Name: name, password: kept}
	directory.accounts[handle] = account
	return account, nil
}

// SignIn is the account, when the handle has one and the password is
// its own. Either mistake gives the same answer, so the answer does not
// tell which handles exist.
func (directory *Directory) SignIn(handle, password string) (Account, bool) {
	account, found := directory.Account(handle)
	if !found {
		newPassword(password)
		return Account{}, false
	}
	return account, account.password.Matches(password)
}

// Account is the account with the handle, if there is one.
func (directory *Directory) Account(handle string) (Account, bool) {
	directory.mutex.Lock()
	defer directory.mutex.Unlock()
	account, found := directory.accounts[handle]
	return account, found
}
