package markup

// elementExamples show each element of the catalogue in use, by the name
// of its function. Their test checks that every element has one.
var elementExamples = map[string]func() IsComponent{
	"Header": headerElement, "Nav": navElement, "Main": mainElement, "Article": articleElement, "Section": sectionElement,
	"Aside": asideElement, "Footer": footerElement, "Search": searchElement, "Address": addressElement,
	"H1": h1Element, "H2": h2Element, "H3": h3Element, "H4": h4Element, "H5": h5Element, "H6": h6Element, "HGroup": hgroupElement,

	"Div": divElement, "P": pElement, "Span": spanElement, "A": aElement, "Strong": strongElement, "Em": emElement,
	"B": bElement, "I": iElement, "U": uElement, "S": sElement, "Small": smallElement, "Mark": markElement,
	"Code": codeElement, "Kbd": kbdElement, "Samp": sampElement, "Var": varElement, "Abbr": abbrElement, "Dfn": dfnElement,
	"Cite": citeElement, "Q": qElement, "Time": timeElement, "Data": dataElement, "Sub": subElement, "Sup": supElement,
	"Ins": insElement, "Del": delElement, "Bdi": bdiElement, "Bdo": bdoElement, "Ruby": rubyElement, "Rt": rtElement,
	"Rp": rpElement, "Br": brElement, "Wbr": wbrElement, "Text": textElement,

	"Ul": ulElement, "Ol": olElement, "Li": liElement, "Menu": menuElement, "Dl": dlElement, "Dt": dtElement, "Dd": ddElement,
	"Figure": figureElement, "FigCaption": figCaptionElement, "Blockquote": blockquoteElement, "Pre": preElement, "Hr": hrElement,

	"Form": formElement, "Input": inputElement, "TextArea": textAreaElement, "Select": selectElement, "Option": optionElement,
	"OptGroup": optGroupElement, "DataList": dataListElement, "Button": buttonElement, "Label": labelElement,
	"FieldSet": fieldSetElement, "Legend": legendElement, "Output": outputElement, "Meter": meterElement, "Progress": progressElement,

	"Details": detailsElement, "Summary": summaryElement, "Dialog": dialogElement, "Template": templateElement,

	"Img": imgElement, "Picture": pictureElement, "Source": sourceElement, "Video": videoElement, "Audio": audioElement,
	"Track": trackElement, "Iframe": iframeElement, "Object": objectElement, "Param": paramElement, "Canvas": canvasElement,
	"Map": mapElement, "Area": areaElement,

	"Table": tableElement, "Caption": captionElement, "THead": theadElement, "TBody": tbodyElement, "TFoot": tfootElement,
	"Tr": trElement, "Th": thElement, "Td": tdElement, "ColGroup": colGroupElement, "Col": colElement,

	"Svg": svgElement, "SvgString": svgStringElement,

	"Html": htmlElement, "Head": headElement, "Body": bodyElement, "Title": titleElement, "Meta": metaElement,
	"Link": linkElement, "Style": styleElement, "Script": scriptElement, "NoScript": noScriptElement, "Base": baseElement,
	"Fragment": fragmentElement,
}

// codeOnlyElements make a page's frame or head, which a preview inside the
// page cannot show, so their pages show the code and the markup.
var codeOnlyElements = map[string]bool{
	"Html": true, "Head": true, "Body": true, "Title": true, "Meta": true, "Link": true, "Style": true, "Script": true,
	"Base": true, "Template": true, "Param": true,
}
