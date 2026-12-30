package generate

import (
	"fmt"
	"io"
	"strings"
	"sync"
)

// Runner runs go generate in one package and returns what it printed.
type Runner func(pkg *Package) ([]byte, error)

// Options configure Run.
type Options struct {
	// Parallel is how many packages run at once; less than 1 means 1.
	Parallel int
	// Output receives each package's output when it finishes.
	Output io.Writer
	// Run generates one package; nil means go generate in its folder.
	Run Runner
}

// Run generates every package, Parallel at a time. A package starts once
// every package of the list that it imports has finished, so a generator
// reading another package's generated code sees it current. When a package
// fails, the packages that import it are skipped and the rest still run.
func Run(packages []*Package, options Options) error {
	if options.Parallel < 1 {
		options.Parallel = 1
	}
	if options.Run == nil {
		options.Run = GoGenerate(nil)
	}
	if options.Output == nil {
		options.Output = io.Discard
	}

	done := map[string]chan struct{}{}
	for _, pkg := range packages {
		done[pkg.ImportPath] = make(chan struct{})
	}
	var (
		slots   = make(chan struct{}, options.Parallel)
		mutex   sync.Mutex
		failed  = map[string]bool{}
		failure []string
		group   sync.WaitGroup
	)
	for _, pkg := range packages {
		group.Add(1)
		go func() {
			defer group.Done()
			defer close(done[pkg.ImportPath])

			blocked := ""
			for _, dependency := range pkg.Deps {
				if finished, listed := done[dependency]; listed {
					<-finished
					mutex.Lock()
					if failed[dependency] && blocked == "" {
						blocked = dependency
					}
					mutex.Unlock()
				}
			}
			if blocked != "" {
				mutex.Lock()
				failed[pkg.ImportPath] = true
				failure = append(failure, pkg.ImportPath+" (skipped: "+blocked+" failed)")
				mutex.Unlock()
				return
			}

			slots <- struct{}{}
			output, err := options.Run(pkg)
			<-slots

			mutex.Lock()
			defer mutex.Unlock()
			if len(output) > 0 || err != nil {
				fmt.Fprintf(options.Output, "# %s\n%s", pkg.ImportPath, output)
				if len(output) > 0 && output[len(output)-1] != '\n' {
					fmt.Fprintln(options.Output)
				}
			}
			if err != nil {
				failed[pkg.ImportPath] = true
				failure = append(failure, pkg.ImportPath+" ("+err.Error()+")")
			}
		}()
	}
	group.Wait()

	if len(failure) > 0 {
		return fmt.Errorf("%d of %d packages failed:\n\t%s", len(failure), len(packages), strings.Join(failure, "\n\t"))
	}
	return nil
}
