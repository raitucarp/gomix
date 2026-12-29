package main

import (
	"net/http"
	"time"
)

func StyledText(message string) IsComponent {
	return Div(Text(message)).
		Element().
		Style(
			Text2xl(),
		)
}

func MainLayout(message string) IsComponent {
	return Div(
		StyledText(message).
			Element().
			Style(
				TextBlue(600),
				Dark(
					TextRed(400),
				),
			),
		Slot(),
	)
}

func AppLayout() IsComponent {
	return MainLayout("Welcome home")
}

func HomeLayout(page *Page) IsComponent {
	return Div(
		Slot(),
		Text("home layout"),
		Div(
			Span(Text("test")).Element().Style(
				Text3xl(),
				GoogleFontPlaywriteDeGrund(),
			),
			Div(
				FaBrandAndroid().Element().Style(Text2xl(), FillRed(300)),
				Span(Text("Font Awesome Brand Android")),
			).Element().Style(FlexBy(Number(1))),
			Div(
				Span(Text("ai acount book")),
				AiFillAccountBook().Element().Style(Text3xl(), FillPurple(900)),
			).Element().Style(FlexBy(Number(1))),
		).Element().Style(CssFlex(), WFull(), JustifyCenter()),
	)
}

func BlogHomePage(page *Page) IsComponent {
	http.SetCookie(page.Response(), &http.Cookie{
		Name:     "my_cookie",
		Value:    "some_value",
		Expires:  time.Now().Add(24 * time.Hour),
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	return Div(
		Div(
			Text("this is response div"),
			Div(Text("inner div")),
		).Element().Id("response-div"),
		Text("Welcome to the blog!"),
		Htmx(
			HtmlButton(Text("testa")).Autofocus().Element().Id("button-good"),
		).Get("/blog/doyouwant").Target("#response-div"),
		Slot(),
		StyledText("whoopa").
			Element().
			PreferredClassName("thanks").
			Style(
				TextRed(900),
				Text2xl(),

				Dark(
					TextGreen(900),
					Text3xl(),

					Hover(
						TextBlue(900),
					),
				),

				Hover(
					Text7xl(),
					TextOrange(900),
					CursorPointer(),
				),
			),
	)
}

func BlogAboutPage(page *Page) IsComponent {
	name := page.Request().PathValue("name")

	return Div(Text(name)).Element().Style(TextGreen(900))
}

func BlogArticleFragment(fragment *Fragment) IsComponent {
	permalinkValue := fragment.Request().PathValue("permalink")

	raitucarpLink := A(
		Text("Raitucarp is " + permalinkValue),
	).Href("https://raitucarp.xyz").Target(TargetBlank)

	return Div(
		Text("what is "+permalinkValue),
		Text(" "),
		raitucarpLink,
	)
}

func ShopLayout(page *Page) IsComponent {
	return Div(
		Text("Shop layout"),
	)
}
