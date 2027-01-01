package tutorial

import _ "embed"

// Commands the tutorials show but do not run.
var (
	//go:embed snippets/new_module.txt
	newModuleCommands string
	//go:embed snippets/aliases.txt
	aliasCommands string
	//go:embed snippets/fragment_request.txt
	fragmentRequest string
	//go:embed snippets/blog_run.txt
	blogRunCommands string
	//go:embed snippets/chat_run.txt
	chatRunCommands string
	//go:embed snippets/dashboard_run.txt
	dashboardRunCommands string
	//go:embed snippets/landing_run.txt
	landingRunCommands string
	//go:embed snippets/theming_run.txt
	themingRunCommands string
	//go:embed snippets/poll_run.txt
	pollRunCommands string
	//go:embed snippets/gallery_run.txt
	galleryRunCommands string
	//go:embed snippets/shortener_run.txt
	shortenerRunCommands string
	//go:embed snippets/quiz_run.txt
	quizRunCommands string
	//go:embed snippets/guestbook_run.txt
	guestbookRunCommands string
	//go:embed snippets/todo_run.txt
	todoRunCommands string
	//go:embed snippets/shop_run.txt
	shopRunCommands string
	//go:embed snippets/expenses_run.txt
	expensesRunCommands string
	//go:embed snippets/contacts_run.txt
	contactsRunCommands string
	//go:embed snippets/cafe_run.txt
	cafeRunCommands string
	//go:embed snippets/booking_run.txt
	bookingRunCommands string
	//go:embed snippets/handbook_run.txt
	handbookRunCommands string
	//go:embed snippets/microblog_run.txt
	microblogRunCommands string
)
