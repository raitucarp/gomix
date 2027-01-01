package microblog

// layout is the frame of every page; each page writes its own header,
// since it shows who is signed in.
func layout() IsComponent {
	return Container(Box(Slot()).AsMain()).SizeMd().Component().Py(12).FontSans()
}
