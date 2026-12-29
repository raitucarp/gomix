package generate

import "os/exec"

// GoGenerate returns a Runner that runs go generate, with the given extra
// flags, in a package's folder.
func GoGenerate(flags []string) Runner {
	return func(pkg *Package) ([]byte, error) {
		command := exec.Command("go", append(append([]string{"generate"}, flags...), ".")...)
		command.Dir = pkg.Dir
		return command.CombinedOutput()
	}
}
