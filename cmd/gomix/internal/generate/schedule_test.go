package generate

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// recorder is a Runner that notes when each package starts and ends.
type recorder struct {
	mutex   sync.Mutex
	events  []string
	running atomic.Int32
	most    atomic.Int32
	fail    map[string]bool
}

func (r *recorder) run(pkg *Package) ([]byte, error) {
	now := r.running.Add(1)
	for {
		most := r.most.Load()
		if now <= most || r.most.CompareAndSwap(most, now) {
			break
		}
	}
	r.note("start " + pkg.ImportPath)
	time.Sleep(10 * time.Millisecond)
	r.note("end " + pkg.ImportPath)
	r.running.Add(-1)
	if r.fail[pkg.ImportPath] {
		return []byte("broken\n"), errors.New("exit status 1")
	}
	return nil, nil
}

func (r *recorder) note(event string) {
	r.mutex.Lock()
	r.events = append(r.events, event)
	r.mutex.Unlock()
}

func (r *recorder) index(event string) int {
	for i, e := range r.events {
		if e == event {
			return i
		}
	}
	return -1
}

func TestPackagesStartAfterThePackagesTheyImport(t *testing.T) {
	packages := []*Package{
		{ImportPath: "app", Deps: []string{"fmt", "ui", "theme"}},
		{ImportPath: "ui", Deps: []string{"theme"}},
		{ImportPath: "theme"},
		{ImportPath: "icons"},
	}
	r := &recorder{}
	if err := Run(packages, Options{Parallel: 4, Run: r.run}); err != nil {
		t.Fatal(err)
	}
	for _, order := range [][2]string{{"end theme", "start ui"}, {"end ui", "start app"}} {
		if r.index(order[0]) > r.index(order[1]) {
			t.Errorf("%q came after %q: %v", order[0], order[1], r.events)
		}
	}
	if len(r.events) != 8 {
		t.Errorf("want every package run once: %v", r.events)
	}
}

func TestAtMostParallelPackagesRunAtOnce(t *testing.T) {
	var packages []*Package
	for _, name := range strings.Fields("a b c d e f g h i j") {
		packages = append(packages, &Package{ImportPath: name})
	}
	r := &recorder{}
	if err := Run(packages, Options{Parallel: 3, Run: r.run}); err != nil {
		t.Fatal(err)
	}
	if most := r.most.Load(); most > 3 || most < 2 {
		t.Errorf("%d packages ran at once, want up to 3 and more than 1", most)
	}
}

func TestAFailureSkipsOnlyTheImporters(t *testing.T) {
	packages := []*Package{
		{ImportPath: "app", Deps: []string{"ui"}},
		{ImportPath: "ui"},
		{ImportPath: "icons"},
	}
	r := &recorder{fail: map[string]bool{"ui": true}}
	var output strings.Builder
	err := Run(packages, Options{Parallel: 2, Run: r.run, Output: &output})
	if err == nil {
		t.Fatal("want an error")
	}
	if r.index("start app") != -1 || r.index("start icons") == -1 {
		t.Errorf("want app skipped and icons run: %v", r.events)
	}
	for _, want := range []string{"2 of 3 packages failed", "ui (exit status 1)", "app (skipped: ui failed)"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
	if !strings.Contains(output.String(), "# ui\nbroken\n") {
		t.Errorf("want ui's output under its name, got %q", output.String())
	}
}
