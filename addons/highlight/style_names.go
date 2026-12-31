package highlight

// The colour styles Chroma registers. Pick one for light mode and one for
// dark mode with Light and Dark.
const (
	StyleABAP                StyleName = "abap"
	StyleAlgol               StyleName = "algol"
	StyleAlgolNu             StyleName = "algol_nu"
	StyleArduino             StyleName = "arduino"
	StyleAshen               StyleName = "ashen"
	StyleAuraThemeDark       StyleName = "aura-theme-dark"
	StyleAuraThemeDarkSoft   StyleName = "aura-theme-dark-soft"
	StyleAutumn              StyleName = "autumn"
	StyleAverage             StyleName = "average"
	StyleBase16Snazzy        StyleName = "base16-snazzy"
	StyleBorland             StyleName = "borland"
	StyleBlackAndWhite       StyleName = "bw"
	StyleCatppuccinFrappe    StyleName = "catppuccin-frappe"
	StyleCatppuccinLatte     StyleName = "catppuccin-latte"
	StyleCatppuccinMacchiato StyleName = "catppuccin-macchiato"
	StyleCatppuccinMocha     StyleName = "catppuccin-mocha"
	StyleColorful            StyleName = "colorful"
	StyleDarcula             StyleName = "darcula"
	StyleDoomOne             StyleName = "doom-one"
	StyleDoomOne2            StyleName = "doom-one2"
	StyleDracula             StyleName = "dracula"
	StyleEmacs               StyleName = "emacs"
	StyleEvergarden          StyleName = "evergarden"
	StyleFriendly            StyleName = "friendly"
	StyleFruity              StyleName = "fruity"
	StyleGitHub              StyleName = "github"
	StyleGitHubDark          StyleName = "github-dark"
	StyleGruvbox             StyleName = "gruvbox"
	StyleGruvboxLight        StyleName = "gruvbox-light"
	StyleHighContrast        StyleName = "hr_high_contrast"
	StyleHighContrastDark    StyleName = "hrdark"
	StyleIgor                StyleName = "igor"
	StyleKanagawaDragon      StyleName = "kanagawa-dragon"
	StyleKanagawaLotus       StyleName = "kanagawa-lotus"
	StyleKanagawaWave        StyleName = "kanagawa-wave"
	StyleLovelace            StyleName = "lovelace"
	StyleManni               StyleName = "manni"
	StyleModusOperandi       StyleName = "modus-operandi"
	StyleModusVivendi        StyleName = "modus-vivendi"
	StyleMonokai             StyleName = "monokai"
	StyleMonokaiLight        StyleName = "monokailight"
	StyleMurphy              StyleName = "murphy"
	StyleNative              StyleName = "native"
	StyleNord                StyleName = "nord"
	StyleNordic              StyleName = "nordic"
	StyleOneDark             StyleName = "onedark"
	StyleOnesEnterprise      StyleName = "onesenterprise"
	StyleParaisoDark         StyleName = "paraiso-dark"
	StyleParaisoLight        StyleName = "paraiso-light"
	StylePastie              StyleName = "pastie"
	StylePerldoc             StyleName = "perldoc"
	StylePygments            StyleName = "pygments"
	StyleRainbowDash         StyleName = "rainbow_dash"
	StyleRosePine            StyleName = "rose-pine"
	StyleRosePineDawn        StyleName = "rose-pine-dawn"
	StyleRosePineMoon        StyleName = "rose-pine-moon"
	StyleRPGLE               StyleName = "rpgle"
	StyleRRT                 StyleName = "rrt"
	StyleSolarizedDark       StyleName = "solarized-dark"
	StyleSolarizedDark256    StyleName = "solarized-dark256"
	StyleSolarizedLight      StyleName = "solarized-light"
	StyleSwapoff             StyleName = "swapoff"
	StyleTango               StyleName = "tango"
	StyleTokyoNightDay       StyleName = "tokyonight-day"
	StyleTokyoNightMoon      StyleName = "tokyonight-moon"
	StyleTokyoNightNight     StyleName = "tokyonight-night"
	StyleTokyoNightStorm     StyleName = "tokyonight-storm"
	StyleTrac                StyleName = "trac"
	StyleVim                 StyleName = "vim"
	StyleVisualStudio        StyleName = "vs"
	StyleVulcan              StyleName = "vulcan"
	StyleWitchhazel          StyleName = "witchhazel"
	StyleXcode               StyleName = "xcode"
	StyleXcodeDark           StyleName = "xcode-dark"
)

// styleNames lists every StyleName, for tests.
var styleNames = []StyleName{
	StyleABAP,
	StyleAlgol,
	StyleAlgolNu,
	StyleArduino,
	StyleAshen,
	StyleAuraThemeDark,
	StyleAuraThemeDarkSoft,
	StyleAutumn,
	StyleAverage,
	StyleBase16Snazzy,
	StyleBorland,
	StyleBlackAndWhite,
	StyleCatppuccinFrappe,
	StyleCatppuccinLatte,
	StyleCatppuccinMacchiato,
	StyleCatppuccinMocha,
	StyleColorful,
	StyleDarcula,
	StyleDoomOne,
	StyleDoomOne2,
	StyleDracula,
	StyleEmacs,
	StyleEvergarden,
	StyleFriendly,
	StyleFruity,
	StyleGitHub,
	StyleGitHubDark,
	StyleGruvbox,
	StyleGruvboxLight,
	StyleHighContrast,
	StyleHighContrastDark,
	StyleIgor,
	StyleKanagawaDragon,
	StyleKanagawaLotus,
	StyleKanagawaWave,
	StyleLovelace,
	StyleManni,
	StyleModusOperandi,
	StyleModusVivendi,
	StyleMonokai,
	StyleMonokaiLight,
	StyleMurphy,
	StyleNative,
	StyleNord,
	StyleNordic,
	StyleOneDark,
	StyleOnesEnterprise,
	StyleParaisoDark,
	StyleParaisoLight,
	StylePastie,
	StylePerldoc,
	StylePygments,
	StyleRainbowDash,
	StyleRosePine,
	StyleRosePineDawn,
	StyleRosePineMoon,
	StyleRPGLE,
	StyleRRT,
	StyleSolarizedDark,
	StyleSolarizedDark256,
	StyleSolarizedLight,
	StyleSwapoff,
	StyleTango,
	StyleTokyoNightDay,
	StyleTokyoNightMoon,
	StyleTokyoNightNight,
	StyleTokyoNightStorm,
	StyleTrac,
	StyleVim,
	StyleVisualStudio,
	StyleVulcan,
	StyleWitchhazel,
	StyleXcode,
	StyleXcodeDark,
}
