package element

import (
	"bytes"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

type Direction string

const (
	DirectionLtr  Direction = "ltr"
	DirectionRtl  Direction = "rtl"
	DirectionAuto Direction = "auto"
)

type KeyHint string

const (
	KeyHintDone     KeyHint = "Done"
	KeyHintEnter    KeyHint = "Enter"
	KeyHintGo       KeyHint = "Go"
	KeyHintNext     KeyHint = "Next"
	KeyHintPrevious KeyHint = "Previous"
	KeyHintSearch   KeyHint = "Search"
	KeyHintSend     KeyHint = "Send"
)

type InputMode string

const (
	InputModeDecimal InputMode = "decimal"
	InputModeEmail   InputMode = "text"
	InputModeNone    InputMode = "none"
	InputModeNumeric InputMode = "numeric"
	InputModeSearch  InputMode = "search"
	InputModeTel     InputMode = "tel"
	InputModeText    InputMode = "text"
	InputModeUrl     InputMode = "url"
)

type TranslateOptions string

const (
	TranslateYes TranslateOptions = "yes"
	TranslateNo  TranslateOptions = "no"
)

type globalAttributes interface {
	AccessKey(keys ...rune) *HtmlElement
	Class(classnames ...string) *HtmlElement
	ContentEditable(editable bool) *HtmlElement
	Data(name string, value string) *HtmlElement
	Dir(dir Direction) *HtmlElement
	Draggable(draggable bool) *HtmlElement
	EnterKeyHint(hint KeyHint) *HtmlElement
	Hidden() *HtmlElement
	Id(id string) *HtmlElement
	Inert() *HtmlElement
	InputMode(mode InputMode) *HtmlElement
	Lang(langcode LanguageCode) *HtmlElement
	Popover() *HtmlElement
	Spellcheck(check bool) *HtmlElement
	Style(styles map[string]any) *HtmlElement
	TabIndex(number int) *HtmlElement
	Title(text string) *HtmlElement
	Translate(translate TranslateOptions) *HtmlElement
}

type IsElement interface {
	Element() *HtmlElement
}

func Element(el IsElement) *HtmlElement {
	a := el
	return a.Element()
}

type HtmlElement struct {
	node          *html.Node
	theme         *theme.Theme
	style         map[styles.StyleVariant]styles.Props
	prefClassName string
	prefixCss     string
}

func (e *HtmlElement) As(element IsElement) *HtmlElement {
	e.node.Data = element.Element().node.Data
	return e
}

func (e *HtmlElement) AddAttribute(key string, value string) {
	currentAttrIndex := slices.IndexFunc(e.node.Attr, func(attr html.Attribute) bool {
		return key == attr.Key
	})

	if currentAttrIndex > -1 {
		e.node.Attr[currentAttrIndex].Val = value
	} else {
		e.node.Attr = append(e.node.Attr, html.Attribute{Namespace: "", Key: key, Val: value})
	}
	e.node.Attr = withoutTranslation(e.node.Attr, key)
}

func (e *HtmlElement) AddAttributeBool(key string) {
	currentAttrIndex := slices.IndexFunc(e.node.Attr, func(attr html.Attribute) bool {
		return key == attr.Key
	})

	if currentAttrIndex < 0 {
		e.node.Attr = append(e.node.Attr, html.Attribute{Namespace: "", Key: key})
	}
}

// RemoveAttribute removes an attribute, if the element has it.
func (e *HtmlElement) RemoveAttribute(key string) {
	e.node.Attr = slices.DeleteFunc(e.node.Attr, func(attr html.Attribute) bool {
		return key == attr.Key
	})
}

func (e *HtmlElement) GetAttribute(key string) string {
	for _, attr := range e.node.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}

	return ""
}

func (e *HtmlElement) GetData(key string) string {
	return e.GetAttribute("data-" + key)
}

// Children appends elements to the element, skipping any that is nil.
func (e *HtmlElement) Children(children ...IsElement) *HtmlElement {
	for _, el := range children {
		if el == nil {
			continue
		}
		e.node.AppendChild(el.Element().GetNode())
	}
	return e
}

func (e *HtmlElement) Render() string {
	var buffer bytes.Buffer
	html.Render(&buffer, e.node)

	return buffer.String()
}

// AccessKey sets the key that, with the browser's modifier keys, moves
// to or activates the element. Give more keys for the browser to choose
// the first it can use: AccessKey('s').
func (e *HtmlElement) AccessKey(keys ...rune) *HtmlElement {
	written := make([]string, len(keys))
	for index, key := range keys {
		written[index] = string(key)
	}
	e.AddAttribute("accesskey", strings.Join(written, " "))
	return e
}

func (e *HtmlElement) Class(classnames ...string) *HtmlElement {
	existingClassName := []string{}
	for _, attr := range e.node.Attr {
		if attr.Key == "class" {
			existingClassName = append(existingClassName, strings.Split(attr.Val, " ")...)
			break
		}
	}

	existingClassName = append(existingClassName, classnames...)
	e.AddAttribute("class", strings.Join(existingClassName, " "))
	return e
}

func (e *HtmlElement) ContentEditable(editable bool) *HtmlElement {
	if editable {
		e.AddAttributeBool("contenteditable")
	} else {
		for i, attr := range e.node.Attr {
			if attr.Key == "contenteditable" {
				e.node.Attr = slices.Delete(e.node.Attr, i, i+1)
			}
		}
	}
	return e
}

func (e *HtmlElement) Data(name string, value string) *HtmlElement {
	e.AddAttribute(strings.Join([]string{"data", name}, "-"), value)

	return e
}

func (e *HtmlElement) Dir(dir Direction) *HtmlElement {
	e.AddAttribute("dir", string(dir))
	return e
}
func (e *HtmlElement) Draggable(draggable bool) *HtmlElement {
	e.AddAttributeBool("draggable")
	return e
}
func (e *HtmlElement) EnterKeyHint(hint KeyHint) *HtmlElement {
	e.AddAttribute("enterkeyhint", string(hint))
	return e
}
func (e *HtmlElement) Hidden() *HtmlElement {
	e.AddAttributeBool("hidden")
	return e
}
func (e *HtmlElement) Id(identifier ElementIdentifier) *HtmlElement {
	e.AddAttribute("id", string(identifier))
	return e
}
func (e *HtmlElement) Inert() *HtmlElement {
	e.AddAttributeBool("inert")
	return e
}
func (e *HtmlElement) InputMode(mode InputMode) *HtmlElement {
	e.AddAttribute("inputmode", string(mode))
	return e
}

// Lang says the language of the element's text.
//
//gomix:noshortcuts
func (e *HtmlElement) Lang(langcode LanguageCode) *HtmlElement {
	e.AddAttribute("lang", string(langcode))
	return e
}
func (e *HtmlElement) Popover() *HtmlElement {
	e.AddAttributeBool("popover")
	return e
}
func (e *HtmlElement) Spellcheck(check bool) *HtmlElement {
	e.AddAttribute("spellcheck", strconv.FormatBool(check))
	return e
}

// Role says what the element is to assistive technology, when its tag
// does not say so already.
func (e *HtmlElement) Role(role AriaRole) *HtmlElement {
	e.AddAttribute("role", string(role))
	return e
}

func (e *HtmlElement) PreferredClassName(className string) *HtmlElement {
	e.prefClassName = className
	return e
}

func (e *HtmlElement) PrefixCss(prefixCss string) *HtmlElement {
	e.prefixCss = prefixCss
	return e
}

func (e *HtmlElement) ClassName() string {
	className := e.prefClassName

	if className == "" {
		className = e.styleClassName()
	}
	return className
}

func (e *HtmlElement) Style(props ...styles.ApplyProp) *HtmlElement {
	e.style = styles.ApplyStyle(e.theme, props...)

	// Variants and declarations are written in sorted order: the attributes
	// feed the class-name hash, so map iteration order would make class names
	// (and the generated CSS) change from run to run.
	for _, variant := range slices.Sorted(maps.Keys(e.style)) {
		props := e.style[variant]
		styleProps := []string{}
		for _, prop := range slices.Sorted(maps.Keys(props)) {
			styleProps = append(styleProps, strings.Join([]string{string(prop), props[prop]}, ":"))
		}

		styleKey := "style-" + variant.Name()
		styleValue := strings.Join(styleProps, ";")
		currentValue := e.GetData(styleKey)
		if currentValue != "" {
			styleValue = currentValue + ";" + styleValue
		}

		e.Data(styleKey, styleValue)
	}

	e.Data("classname", e.ClassName())

	return e
}
func (e *HtmlElement) TabIndex(number int) *HtmlElement {
	e.AddAttribute("tabindex", strconv.Itoa(number))
	return e
}

func (e *HtmlElement) CSSProperty(key string, value string) *HtmlElement {
	e.Style(styles.CSSProperty(key, value))
	return e
}

func (e *HtmlElement) Title(text string) *HtmlElement {
	e.AddAttribute("title", text)
	return e
}

func (e *HtmlElement) Translate(translate TranslateOptions) *HtmlElement {
	e.AddAttribute("translate", string(translate))
	return e
}

// aria sets a WAI-ARIA state or property, such as aria-expanded; the
// methods named after each call it.
func (e *HtmlElement) aria(property ariaProperty, value string) *HtmlElement {
	e.AddAttribute("aria-"+string(property), value)
	return e
}

// Aria sets a WAI-ARIA state or property by its name.
//
// Deprecated: use the method named after the property, such as
// AriaHidden(true) or AriaLabel(text), whose name cannot be misspelled.
func (e *HtmlElement) Aria(property ariaProperty, value string) *HtmlElement {
	return e.aria(property, value)
}

func (e *HtmlElement) GetNode() *html.Node {
	return e.node
}

func (e *HtmlElement) ChangeTagName(tagName string) *html.Node {
	e.node.Data = tagName
	return e.node
}

func (e *HtmlElement) Element() *HtmlElement {
	return e
}

func CreateElementByNode(node *html.Node) *HtmlElement {
	return &HtmlElement{node: node}
}
