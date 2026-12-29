package main

import (
	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/addons/htmx"
	modern_normalize "github.com/raitucarp/gomix/addons/modern-normalize"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/disclosure"
	layoutComponent "github.com/raitucarp/gomix/components/layout"
	"github.com/raitucarp/gomix/components/media_and_icons"
	"github.com/raitucarp/gomix/components/typography"
	"github.com/raitucarp/gomix/components/utility"
	"github.com/raitucarp/gomix/element"
	fa5 "github.com/raitucarp/gomix/icons/fontawesome-5"

	googlefonts "github.com/raitucarp/gomix/addons/google-fonts"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

type isComponent = components.IsComponent
type page_path = gomix.LocationPath
type fragment_path = gomix.FragmentPath
type css = gomix.CSS

// app scope alias
var app = gomix.App
var name = gomix.Name
var addons = gomix.Addons
var web_addons = gomix.WebAddons
var port = gomix.Port
var features = gomix.Features
var logger = gomix.Logger
var app_layout = gomix.Layout
var web = gomix.Web
var scripts = gomix.Scripts
var page_at = gomix.PageAt
var fragment_at = gomix.FragmentAt
var style_global = gomix.StyleGlobal
var style = gomix.Style
var not_found_page = gomix.NotFoundPage
var layout = gomix.PageLayout
var title_template = gomix.TitleTemplate
var static = gomix.Static

// fragment scope
var fragment = gomix.FragmentComponent

// page scope
var title_ = gomix.PageTitle
var component = gomix.PageComponent
var fragment_component = gomix.FragmentComponent
var static_paths = gomix.StaticGenerationPath

// addons scope alias
var _htmx = htmx.Addon
var _modern_normalize = modern_normalize.Addon
var usePlaywriteDeGrundFont = googlefonts.UseGoogleFontPlaywriteDeGrund
var _alpine_addon = alpinejs.Alpine
var alpine = alpinejs.Alpine

// element scope
var div = element.Div
var aside = element.Aside
var Main = element.Main
var text = element.Text
var slot = utility.Slot
var el = element.Element
var button = element.Button
var a = element.A
var span = element.Span
var Htmx = htmx.Htmx

// style scope

var hover = styles.Hover
var dark = styles.Dark
var md = styles.Md
var text_2xl = styles.Text2xl
var text_white = styles.TextWhite
var text_3xl = styles.Text3xl
var text_7xl = styles.Text7xl
var text_red = styles.TextRed
var text_orange = styles.TextOrange
var text_blue = styles.TextBlue
var text_green = styles.TextGreen
var cursor_pointer = styles.CursorPointer
var bg_slate = styles.BgSlate
var bg_slate_alpha = styles.BgSlateAlpha
var inline = styles.Inline
var width_by = styles.WBy
var px = value.Px[float64]
var flex_1 = styles.FlexBy(value.Number(1))
var fill_red = styles.FillRed
var overflowY_scroll = styles.OverflowYScroll

// components
var HStack = layoutComponent.HStack
var VStack = layoutComponent.VStack
var Text = typography.Text
var Icon = media_and_icons.Icon
var List = typography.List
var Link = typography.Link
var ListItem = typography.ListItem
var ForEachComponentLink = utility.ForEach[ComponentLink]
var ForComponentGroup = utility.ForEach[ComponentGroup]

var Accordion = disclosure.Accordion
var AccordionItem = disclosure.AccordionItem

// font awesome
var fa_brand_android = fa5.FaBrandAndroid

var rem = value.Rem[float64]
