package gomix

// A route types a fragment's address the same way it types a page's: the
// fragment is served at FragmentPath, its static files are listed by
// GenerateFragments, and Address reads the address back from the
// fragment's request.
//
//	var SourceRoute = NewRoute[SourceAddress]("/source/{name}")
//
//	FragmentAt(SourceRoute.FragmentPath(), FragmentComponent(source), SourceRoute.GenerateFragments(addresses...))

// FragmentPath is the route's pattern, for FragmentAt.
func (route *Route[Address]) FragmentPath() FragmentPath {
	return FragmentPath(route.path)
}

// GenerateFragments lists the fragments of the route a static build
// writes, one for each address, as Generate does for pages. A static file
// has no query string, so only the path of each address counts.
func (route *Route[Address]) GenerateFragments(addresses ...Address) AppParam {
	return FragmentStaticGenerationPath(route.paths(addresses)...)
}

// paths fills the route's pattern with each address.
func (route *Route[Address]) paths(addresses []Address) []string {
	paths := make([]string, len(addresses))
	for index, address := range addresses {
		paths[index] = route.pathOf(address)
	}
	return paths
}
