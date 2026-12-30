package glyph

import lu "github.com/raitucarp/gomix/icons/lucide"

// The glyphs components draw.
const (
	ChevronDown  Name = "chevron-down"
	ChevronUp    Name = "chevron-up"
	ChevronLeft  Name = "chevron-left"
	ChevronRight Name = "chevron-right"
	Check        Name = "check"
	Close        Name = "close"
	Minus        Name = "minus"
	Plus         Name = "plus"
	Dot          Name = "dot"
	Calendar     Name = "calendar"
	Eye          Name = "eye"
	EyeOff       Name = "eye-off"
	Search       Name = "search"
	Info         Name = "info"
	Warning      Name = "warning"
	Error        Name = "error"
	Success      Name = "success"
	Copy         Name = "copy"
	More         Name = "more"
	Grip         Name = "grip"
	Star         Name = "star"
	Upload       Name = "upload"
	Menu         Name = "menu"
	Spinner      Name = "spinner"
)

// defaults are the Lucide icons drawn for each glyph.
var defaults = map[Name]Icon{
	ChevronDown:  lu.LuChevronDown,
	ChevronUp:    lu.LuChevronUp,
	ChevronLeft:  lu.LuChevronLeft,
	ChevronRight: lu.LuChevronRight,
	Check:        lu.LuCheck,
	Close:        lu.LuX,
	Minus:        lu.LuMinus,
	Plus:         lu.LuPlus,
	Dot:          lu.LuDot,
	Calendar:     lu.LuCalendar,
	Eye:          lu.LuEye,
	EyeOff:       lu.LuEyeOff,
	Search:       lu.LuSearch,
	Info:         lu.LuInfo,
	Warning:      lu.LuTriangleAlert,
	Error:        lu.LuCircleAlert,
	Success:      lu.LuCircleCheck,
	Copy:         lu.LuCopy,
	More:         lu.LuEllipsis,
	Grip:         lu.LuGripVertical,
	Star:         lu.LuStar,
	Upload:       lu.LuUpload,
	Menu:         lu.LuMenu,
	Spinner:      lu.LuLoaderCircle,
}
