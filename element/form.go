package element

import "golang.org/x/net/html"

type IsForm interface {
	IsFormElement()
	Element() *HtmlElement
	Render() string
}

type form struct {
	el *HtmlElement
}

// AcceptCharset says how the form's fields are encoded when sent:
// AcceptCharsetUTF8().
func (f *form) AcceptCharset(encoding CharacterEncoding) *form {
	f.el.AddAttribute("accept-charset", string(encoding))
	return f
}

func (f *form) Action(url string) *form {
	f.el.AddAttribute("action", url)
	return f
}

type AutoComplete bool

func (m AutoComplete) String() string {
	if m {
		return "on"
	}
	return "off"
}

func (f *form) AutoComplete(option AutoComplete) *form {
	f.el.AddAttribute("autocomplete", option.String())
	return f
}

// FormEncoding is how a form's fields are written into the request that
// sends them.
type FormEncoding string

const (
	// FormEncodingURLEncoded writes the fields as an address's query, with
	// spaces as "+" and other characters escaped. It is the default.
	FormEncodingURLEncoded FormEncoding = "application/x-www-form-urlencoded"
	// FormEncodingMultipart sends each field as a part of its own, which
	// a form that uploads files needs.
	FormEncodingMultipart FormEncoding = "multipart/form-data"
	// FormEncodingPlainText sends the fields as plain lines, unescaped:
	// for reading by people, not by servers.
	FormEncodingPlainText FormEncoding = "text/plain"
)

// Encoding says how the form's fields are written into the request:
// EncodingMultipart() for a form that uploads files.
func (f *form) Encoding(encoding FormEncoding) *form {
	f.el.AddAttribute("enctype", string(encoding))
	return f
}

type FormMethod string

const (
	GetFormMethod    FormMethod = "get"    //	Default. Appends the form data to the URL in name/value pairs: URL?name=value&name=value
	PostFormMethod   FormMethod = "post"   //	Sends the form data as an HTTP post transaction
	DialogFormMethod FormMethod = "dialog" //	Sends the form data as a modal dialog box
)

func (f *form) Method(method FormMethod) *form {
	f.el.AddAttribute("method", string(method))
	return f
}

func (f *form) Name(text string) *form {
	f.el.AddAttribute("name", text)
	return f
}

func (f *form) NoValidate() *form {
	f.el.AddAttributeBool("novalidate")
	return f
}

type FormRel string

const (
	FormRelExternal   FormRel = "external"   //	Specifies that the referenced document is not a part of the current site
	FormRelHelp       FormRel = "help"       //	Links to a help document
	FormRelLicense    FormRel = "license"    //	Links to copyright information for the document
	FormRelNext       FormRel = "next"       //	The next document in a selection
	FormRelNofollow   FormRel = "nofollow"   //	Links to an unendorsed document, like a paid link. ("nofollow" is used by Google, to specify that the Google search spider should not follow that link)
	FormRelNoOpener   FormRel = "noopener"   //
	FormRelNoReferrer FormRel = "noreferrer" //	Specifies that the browser should not send a HTTP referrer header if the user follows the hyperlink
	FormRelOpener     FormRel = "opener"     //
	FormRelPrev       FormRel = "prev"       //	The previous document in a selection
	FormRelSearch     FormRel = "search"     //	Links to a search tool for the document
)

func (f *form) Rel(rel FormRel) *form {
	f.el.AddAttribute("rel", string(rel))
	return f
}

type FormTarget string

const (
	FormTargetBlank  FormTarget = "_blank"  //The response is displayed in a new window or tab
	FormTargetSelf   FormTarget = "_self"   //The response is displayed in the same frame (this is default)
	FormTargetParent FormTarget = "_parent" //The response is displayed in the parent frame
	FormTargetTop    FormTarget = "_top"    //The response is displayed in the full body of the window
)

func (f *form) Target(target FormTarget) *form {
	f.el.AddAttribute("target", string(target))
	return f
}

func (f *form) Element() *HtmlElement { return f.el }
func (f *form) Render() string        { return f.el.Render() }

// Form renders a form holding children: fields, fieldsets, buttons or any
// other element.
func Form(children ...IsElement) *form {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "form",
		},
	}

	el.Children(children...)

	f := &form{el: el}

	return f
}
