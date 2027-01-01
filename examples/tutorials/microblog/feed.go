package microblog

import (
	"slices"
	"sync"
	"time"
)

// Post is a short post as a reader sees it: who wrote it, when, how many
// like it, and whether the reader does.
type Post struct {
	Number  int
	Author  Account
	Text    string
	Written time.Time
	Likes   int
	Liked   bool
}

// entry is a post as the feed keeps it.
type entry struct {
	number  int
	author  string
	text    string
	written time.Time
	likers  map[string]bool
}

// Feed keeps every post and who follows whom, behind a mutex.
type Feed struct {
	mutex     sync.Mutex
	directory *Directory
	entries   []*entry
	follows   map[string]map[string]bool
}

// NewFeed is an empty feed whose authors are in the directory.
func NewFeed(directory *Directory) *Feed {
	return &Feed{directory: directory, follows: map[string]map[string]bool{}}
}

// Publish adds a post by the author, written now.
func (feed *Feed) Publish(author, text string, written time.Time) Post {
	feed.mutex.Lock()
	defer feed.mutex.Unlock()
	added := &entry{number: len(feed.entries) + 1, author: author, text: text, written: written, likers: map[string]bool{}}
	feed.entries = append(feed.entries, added)
	return feed.view(added, author)
}

// Page is a page of posts, newest first, that the filter keeps, from
// before the numbered post (0 for the newest), and whether older ones
// remain.
func (feed *Feed) Page(reader string, keep func(author string) bool, before, count int) ([]Post, bool) {
	feed.mutex.Lock()
	defer feed.mutex.Unlock()
	var posts []Post
	for _, kept := range slices.Backward(feed.entries) {
		if before > 0 && kept.number >= before || !keep(kept.author) {
			continue
		}
		if len(posts) == count {
			return posts, true
		}
		posts = append(posts, feed.view(kept, reader))
	}
	return posts, false
}

// Timeline keeps the reader's own posts and those of the people they
// follow; someone not signed in sees everyone's.
func (feed *Feed) Timeline(reader string) func(author string) bool {
	return func(author string) bool {
		return reader == "" || author == reader || feed.follows[reader][author]
	}
}

// ToggleLike likes the post for the reader, or takes the like back.
func (feed *Feed) ToggleLike(number int, reader string) (Post, bool) {
	feed.mutex.Lock()
	defer feed.mutex.Unlock()
	if number < 1 || number > len(feed.entries) {
		return Post{}, false
	}
	liked := feed.entries[number-1]
	if liked.likers[reader] {
		delete(liked.likers, reader)
	} else {
		liked.likers[reader] = true
	}
	return feed.view(liked, reader), true
}

// Follows reports whether the reader follows the author.
func (feed *Feed) Follows(reader, author string) bool {
	feed.mutex.Lock()
	defer feed.mutex.Unlock()
	return feed.follows[reader][author]
}

// ToggleFollow follows the author for the reader, or stops.
func (feed *Feed) ToggleFollow(reader, author string) {
	feed.mutex.Lock()
	defer feed.mutex.Unlock()
	if feed.follows[reader] == nil {
		feed.follows[reader] = map[string]bool{}
	}
	if feed.follows[reader][author] {
		delete(feed.follows[reader], author)
	} else {
		feed.follows[reader][author] = true
	}
}

// view is the entry as the reader sees it; the caller holds the mutex.
func (feed *Feed) view(kept *entry, reader string) Post {
	author, _ := feed.directory.Account(kept.author)
	return Post{Number: kept.number, Author: author, Text: kept.text, Written: kept.written, Likes: len(kept.likers), Liked: kept.likers[reader]}
}
