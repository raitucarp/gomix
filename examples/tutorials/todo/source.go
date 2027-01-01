package todo

import "embed"

// Source is the tutorial's own code, which the documentation quotes.
//
//go:embed doc.go task.go task_list.go names.go task_route.go title.go add_form.go task_item.go task_list_view.go remaining.go home_page.go add_fragment.go task_fragment.go clear_fragment.go layout.go routes.go cmd/todo/main.go
var Source embed.FS
