package site

// groupIcon is the icon beside a group of pages in the sidebar. Groups of
// the same name in different sections, such as Forms or Layout, share one.
func groupIcon(group string) IsComponent {
	switch group {
	// Shared by several sections.
	case "Layout":
		return LuLayoutDashboard()
	case "Typography":
		return LuType()
	case "Forms":
		return LuTextCursorInput()
	case "Tables":
		return LuTable()
	case "SVG":
		return LuPenTool()

	// Components.
	case "Buttons":
		return LuMousePointerClick()
	case "Collections":
		return LuLayers()
	case "Overlays":
		return LuSquareDashed()
	case "Disclosure":
		return LuChevronsUpDown()
	case "Feedback":
		return LuBell()
	case "Data display":
		return LuLayoutGrid()
	case "Date and time":
		return LuCalendarDays()
	case "Formatting":
		return LuHash()
	case "Utilities":
		return LuWrench()

	// Elements.
	case "Sections and headings":
		return LuHeading()
	case "Text":
		return LuPilcrow()
	case "Lists and grouping":
		return LuListTree()
	case "Interactive elements":
		return LuMousePointer()
	case "Media":
		return LuImage()
	case "The document and its head":
		return LuFileCode()

	// Styles.
	case "Design system":
		return LuSwatchBook()
	case "Flexbox and grid":
		return LuColumns3()
	case "Spacing":
		return LuMoveHorizontal()
	case "Sizing":
		return LuRuler()
	case "Backgrounds":
		return LuPaintBucket()
	case "Borders":
		return LuSquare()
	case "Effects":
		return LuSparkles()
	case "Filters":
		return LuSlidersHorizontal()
	case "Transitions and animation":
		return LuPlay()
	case "Transforms":
		return LuRotate3D()
	case "Interactivity":
		return LuHand()

	// Reference.
	case "Core packages":
		return LuPackage()
	case "Addons":
		return LuPuzzle()
	case "Components":
		return LuBlocks()
	}
	return LuFolder()
}
