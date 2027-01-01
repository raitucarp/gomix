package site

// PageGroup gathers a section's pages under a heading in its navigation,
// such as a component's category. A group of one name in several
// sections, such as Forms or Layout, is one group, with one icon.
type PageGroup struct {
	// Title names the group, said in the page's language.
	Title LanguagePhrase
	// Icon draws the group beside its title in the sidebar.
	Icon func() IsComponent
}

// newPageGroup is a group with its title and icon.
func newPageGroup(title LanguagePhrase, icon func() IsComponent) *PageGroup {
	return &PageGroup{Title: title, Icon: icon}
}

// The groups of pages, by the sections that use them.
var (
	// Shared by several sections.
	LayoutGroup         = newPageGroup(SiteMessages.GroupLayout(), func() IsComponent { return LuLayoutDashboard() })
	TypographyGroup     = newPageGroup(SiteMessages.GroupTypography(), func() IsComponent { return LuType() })
	FormsGroup          = newPageGroup(SiteMessages.GroupForms(), func() IsComponent { return LuTextCursorInput() })
	TablesGroup         = newPageGroup(SiteMessages.GroupTables(), func() IsComponent { return LuTable() })
	VectorGraphicsGroup = newPageGroup(SiteMessages.GroupVectorGraphics(), func() IsComponent { return LuPenTool() })

	// Components.
	ButtonsGroup     = newPageGroup(SiteMessages.GroupButtons(), func() IsComponent { return LuMousePointerClick() })
	CollectionsGroup = newPageGroup(SiteMessages.GroupCollections(), func() IsComponent { return LuLayers() })
	OverlaysGroup    = newPageGroup(SiteMessages.GroupOverlays(), func() IsComponent { return LuSquareDashed() })
	DisclosureGroup  = newPageGroup(SiteMessages.GroupDisclosure(), func() IsComponent { return LuChevronsUpDown() })
	FeedbackGroup    = newPageGroup(SiteMessages.GroupFeedback(), func() IsComponent { return LuBell() })
	DataDisplayGroup = newPageGroup(SiteMessages.GroupDataDisplay(), func() IsComponent { return LuLayoutGrid() })
	DateAndTimeGroup = newPageGroup(SiteMessages.GroupDateAndTime(), func() IsComponent { return LuCalendarDays() })
	FormattingGroup  = newPageGroup(SiteMessages.GroupFormatting(), func() IsComponent { return LuHash() })
	UtilitiesGroup   = newPageGroup(SiteMessages.GroupUtilities(), func() IsComponent { return LuWrench() })
	MarketingGroup   = newPageGroup(SiteMessages.GroupMarketing(), func() IsComponent { return LuMegaphone() })

	// Elements.
	SectionsAndHeadingsGroup = newPageGroup(SiteMessages.GroupSectionsAndHeadings(), func() IsComponent { return LuHeading() })
	TextGroup                = newPageGroup(SiteMessages.GroupText(), func() IsComponent { return LuPilcrow() })
	ListsAndGroupingGroup    = newPageGroup(SiteMessages.GroupListsAndGrouping(), func() IsComponent { return LuListTree() })
	InteractiveElementsGroup = newPageGroup(SiteMessages.GroupInteractiveElements(), func() IsComponent { return LuMousePointer() })
	MediaGroup               = newPageGroup(SiteMessages.GroupMedia(), func() IsComponent { return LuImage() })
	DocumentGroup            = newPageGroup(SiteMessages.GroupDocument(), func() IsComponent { return LuFileCode() })

	// Styles.
	DesignSystemGroup            = newPageGroup(SiteMessages.GroupDesignSystem(), func() IsComponent { return LuSwatchBook() })
	FlexboxAndGridGroup          = newPageGroup(SiteMessages.GroupFlexboxAndGrid(), func() IsComponent { return LuColumns3() })
	SpacingGroup                 = newPageGroup(SiteMessages.GroupSpacing(), func() IsComponent { return LuMoveHorizontal() })
	SizingGroup                  = newPageGroup(SiteMessages.GroupSizing(), func() IsComponent { return LuRuler() })
	BackgroundsGroup             = newPageGroup(SiteMessages.GroupBackgrounds(), func() IsComponent { return LuPaintBucket() })
	BordersGroup                 = newPageGroup(SiteMessages.GroupBorders(), func() IsComponent { return LuSquare() })
	EffectsGroup                 = newPageGroup(SiteMessages.GroupEffects(), func() IsComponent { return LuSparkles() })
	FiltersGroup                 = newPageGroup(SiteMessages.GroupFilters(), func() IsComponent { return LuSlidersHorizontal() })
	TransitionsAndAnimationGroup = newPageGroup(SiteMessages.GroupTransitionsAndAnimation(), func() IsComponent { return LuPlay() })
	TransformsGroup              = newPageGroup(SiteMessages.GroupTransforms(), func() IsComponent { return LuRotate3D() })
	InteractivityGroup           = newPageGroup(SiteMessages.GroupInteractivity(), func() IsComponent { return LuHand() })
	AnyPropertyGroup             = newPageGroup(SiteMessages.GroupAnyProperty(), func() IsComponent { return LuFolder() })

	// Reference.
	CorePackagesGroup = newPageGroup(SiteMessages.GroupCorePackages(), func() IsComponent { return LuPackage() })
	AddonsGroup       = newPageGroup(SiteMessages.AddonsTitle(), func() IsComponent { return LuPuzzle() })
	ComponentsGroup   = newPageGroup(SiteMessages.ComponentsTitle(), func() IsComponent { return LuBlocks() })
)
