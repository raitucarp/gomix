package main

import (
	"net/http"
	"time"
)

func StyledText(message string) IsComponent {
	return Div(HtmlText(message)).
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
		HtmlText("home layout"),
		HStack(
			Span(HtmlText("test")).Element().Style(
				Text3xl(),
				GoogleFontPlaywriteDeGrund(),
			),
			Div(
				Icon(FaBrandAndroid()).Size2Xl().Component().FillRed(300),
				Span(HtmlText("Font Awesome Brand Android")),
			).Element().Style(FlexBy(Number(1))),
			Div(
				Span(HtmlText("ai acount book")),
				Icon(AiFillAccountBook()).Size3Xl().Component().FillPurple(900),
			).Element().Style(FlexBy(Number(1))),
		).
			Component().
			WFull().
			JustifyCenter(),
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
			HtmlText("this is response div"),
			Div(HtmlText("inner div")),
		).Element().Id("response-div"),
		HtmlText("Welcome to the blog!"),
		Htmx(
			HtmlButton(HtmlText("testa")).Autofocus().Element().Id("button-good"),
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

	return Div(HtmlText(name)).Element().Style(TextGreen(900))
}

func BlogArticleFragment(fragment *Fragment) IsComponent {
	permalinkValue := fragment.Request().PathValue("permalink")

	raitucarpLink := A(
		HtmlText("Raitucarp is " + permalinkValue),
	).Href("https://raitucarp.xyz").Target(TargetBlank)

	return Div(
		HtmlText("what is "+permalinkValue),
		HtmlText(" "),
		raitucarpLink,
	)
}

func ShopLayout(page *Page) IsComponent {
	return Div(
		HtmlText("Shop layout"),
	)
}
