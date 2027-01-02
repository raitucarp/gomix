package site

// componentIcons draw each component in the sidebar, the reference and
// anywhere else a component is listed: a picture of what it looks like or
// what it is for, so a reader can find it by eye.
var componentIcons = map[string]func() IsComponent{
	// Layout.
	"Box":         func() IsComponent { return LuBox() },
	"Flex":        func() IsComponent { return LuColumns3() },
	"Stack":       func() IsComponent { return LuRows3() },
	"Grid":        func() IsComponent { return LuGrid2X2() },
	"SimpleGrid":  func() IsComponent { return LuLayoutGrid() },
	"Container":   func() IsComponent { return LuRectangleHorizontal() },
	"Center":      func() IsComponent { return LuAlignCenterVertical() },
	"Separator":   func() IsComponent { return LuSeparatorHorizontal() },
	"AspectRatio": func() IsComponent { return LuRatio() },
	"Bleed":       func() IsComponent { return LuExpand() },
	"Indicator":   func() IsComponent { return LuBellDot() },
	"Group":       func() IsComponent { return LuGroup() },
	"Wrap":        func() IsComponent { return LuTextWrap() },
	"ScrollArea":  func() IsComponent { return LuScrollText() },
	"Splitter":    func() IsComponent { return LuSquareSplitHorizontal() },
	"Toolbar":     func() IsComponent { return LuPanelTop() },

	// Typography.
	"Text":          func() IsComponent { return LuType() },
	"Heading":       func() IsComponent { return LuHeading() },
	"Link":          func() IsComponent { return LuLink() },
	"StretchedLink": func() IsComponent { return LuLink2() },
	"Code":          func() IsComponent { return LuCode() },
	"CodeBlock":     func() IsComponent { return LuSquareCode() },
	"Kbd":           func() IsComponent { return LuKeyboard() },
	"List":          func() IsComponent { return LuList() },
	"Blockquote":    func() IsComponent { return LuTextQuote() },
	"Em":            func() IsComponent { return LuItalic() },
	"Highlight":     func() IsComponent { return LuTextSearch() },
	"Mark":          func() IsComponent { return LuHighlighter() },
	"Prose":         func() IsComponent { return LuNewspaper() },

	// Buttons.
	"Button":         func() IsComponent { return LuMousePointerClick() },
	"IconButton":     func() IsComponent { return LuSmilePlus() },
	"CloseButton":    func() IsComponent { return LuX() },
	"Toggle":         func() IsComponent { return LuToggleLeft() },
	"DownloadButton": func() IsComponent { return LuDownload() },

	// Forms.
	"Form":             func() IsComponent { return LuClipboardList() },
	"StructForm":       func() IsComponent { return LuTextCursorInput() },
	"Wizard":           func() IsComponent { return LuListChecks() },
	"Field":            func() IsComponent { return LuTextCursor() },
	"Fieldset":         func() IsComponent { return LuFrame() },
	"Input":            func() IsComponent { return LuTextCursorInput() },
	"Textarea":         func() IsComponent { return LuTextAlignStart() },
	"Checkbox":         func() IsComponent { return LuSquareCheck() },
	"CheckboxCard":     func() IsComponent { return LuListChecks() },
	"Radio":            func() IsComponent { return LuCircleDot() },
	"RadioCard":        func() IsComponent { return LuCircleCheck() },
	"Switch":           func() IsComponent { return LuToggleRight() },
	"NativeSelect":     func() IsComponent { return LuChevronsUpDown() },
	"NativeCheckbox":   func() IsComponent { return LuSquareCheckBig() },
	"NativeRadio":      func() IsComponent { return LuDisc() },
	"NumberInput":      func() IsComponent { return LuBinary() },
	"PinInput":         func() IsComponent { return LuRectangleEllipsis() },
	"PasswordInput":    func() IsComponent { return LuKeyRound() },
	"Slider":           func() IsComponent { return LuSlidersHorizontal() },
	"Rating":           func() IsComponent { return LuStar() },
	"SegmentedControl": func() IsComponent { return LuAlignHorizontalSpaceAround() },
	"InlineEdit":       func() IsComponent { return LuPencilLine() },
	"TagsInput":        func() IsComponent { return LuTags() },
	"FileUpload":       func() IsComponent { return LuUpload() },
	"ColorPicker":      func() IsComponent { return LuPipette() },
	"ColorSwatch":      func() IsComponent { return LuPalette() },

	// Collections.
	"Select":   func() IsComponent { return LuListCollapse() },
	"Combobox": func() IsComponent { return LuListFilter() },
	"Listbox":  func() IsComponent { return LuListTodo() },
	"Command":  func() IsComponent { return LuCommand() },
	"TreeView": func() IsComponent { return LuListTree() },
	"Kanban":   func() IsComponent { return LuSquareKanban() },

	// Overlays.
	"Dialog":        func() IsComponent { return LuAppWindow() },
	"Drawer":        func() IsComponent { return LuPanelRight() },
	"Popover":       func() IsComponent { return LuMessageSquare() },
	"Tooltip":       func() IsComponent { return LuMessageSquareText() },
	"ToggleTip":     func() IsComponent { return LuInfo() },
	"HoverCard":     func() IsComponent { return LuIdCard() },
	"Menu":          func() IsComponent { return LuMenu() },
	"ActionBar":     func() IsComponent { return LuPanelBottom() },
	"FloatingPanel": func() IsComponent { return LuPictureInPicture2() },

	// Disclosure.
	"Accordion":      func() IsComponent { return LuChevronsDownUp() },
	"Collapsible":    func() IsComponent { return LuFoldVertical() },
	"Tabs":           func() IsComponent { return LuPanelsTopLeft() },
	"Breadcrumb":     func() IsComponent { return LuChevronsRight() },
	"Pagination":     func() IsComponent { return LuEllipsis() },
	"LoadMore":       func() IsComponent { return LuListPlus() },
	"Steps":          func() IsComponent { return LuListOrdered() },
	"Carousel":       func() IsComponent { return LuGalleryHorizontal() },
	"NavigationMenu": func() IsComponent { return LuCompass() },
	"Tour":           func() IsComponent { return LuFootprints() },

	// Feedback.
	"Alert":              func() IsComponent { return LuTriangleAlert() },
	"Spinner":            func() IsComponent { return LuLoaderCircle() },
	"Progress":           func() IsComponent { return LuChartNoAxesGantt() },
	"ProgressCircle":     func() IsComponent { return LuCircleDashed() },
	"Meter":              func() IsComponent { return LuGauge() },
	"Skeleton":           func() IsComponent { return LuScanLine() },
	"Status":             func() IsComponent { return LuActivity() },
	"EmptyState":         func() IsComponent { return LuInbox() },
	"Toast":              func() IsComponent { return LuBellRing() },
	"NotificationCenter": func() IsComponent { return LuBell() },

	// Data display.
	"Badge":        func() IsComponent { return LuBadge() },
	"Tag":          func() IsComponent { return LuTag() },
	"Avatar":       func() IsComponent { return LuCircleUser() },
	"Card":         func() IsComponent { return LuCreditCard() },
	"Chat":         func() IsComponent { return LuMessagesSquare() },
	"Icon":         func() IsComponent { return LuShapes() },
	"Image":        func() IsComponent { return LuImage() },
	"Clipboard":    func() IsComponent { return LuClipboard() },
	"DataList":     func() IsComponent { return LuSheet() },
	"Marquee":      func() IsComponent { return LuMoveHorizontal() },
	"QRCode":       func() IsComponent { return LuQrCode() },
	"Statistic":    func() IsComponent { return LuTrendingUp() },
	"Table":        func() IsComponent { return LuTable() },
	"DataGrid":     func() IsComponent { return LuTableProperties() },
	"VirtualList":  func() IsComponent { return LuRows4() },
	"Timeline":     func() IsComponent { return LuGitCommitVertical() },
	"ApiReference": func() IsComponent { return LuFileJson() },

	// Date and time.
	"DateInput":  func() IsComponent { return LuCalendarDays() },
	"DatePicker": func() IsComponent { return LuCalendarSearch() },
	"Calendar":   func() IsComponent { return LuCalendar() },
	"Scheduler":  func() IsComponent { return LuCalendarRange() },

	// Formatting.
	"FormatNumber": func() IsComponent { return LuHash() },
	"FormatByte":   func() IsComponent { return LuHardDrive() },
	"FormatDate":   func() IsComponent { return LuCalendarClock() },

	// Utilities.
	"CheckboxIndicator": func() IsComponent { return LuCheck() },
	"RadioIndicator":    func() IsComponent { return LuDot() },
	"Show":              func() IsComponent { return LuEye() },
	"Portal":            func() IsComponent { return LuDoorOpen() },
	"Presence":          func() IsComponent { return LuSparkle() },
	"ClientOnly":        func() IsComponent { return LuMonitor() },
	"SkipNav":           func() IsComponent { return LuSkipForward() },
	"VisuallyHidden":    func() IsComponent { return LuEyeOff() },
	"ThemeScope":        func() IsComponent { return LuSwatchBook() },
	"PrintDocument":     func() IsComponent { return LuPrinter() },

	// Marketing.
	"Hero":         func() IsComponent { return LuPanelTop() },
	"Pricing":      func() IsComponent { return LuTags() },
	"Testimonial":  func() IsComponent { return LuQuote() },
	"CallToAction": func() IsComponent { return LuMegaphone() },
}

// ComponentIcon is the icon of the component named name, such as
// "CheckboxCard", for pages that list components.
func ComponentIcon(name string) (func() IsComponent, bool) {
	icon, found := componentIcons[name]
	return icon, found
}
