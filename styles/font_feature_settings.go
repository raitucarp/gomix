package styles

import "github.com/raitucarp/gomix/value"

// fontFeatureSettingsProp is the font-feature-settings property: which
// OpenType features of a font are on.
const fontFeatureSettingsProp Prop = "font-feature-settings"

// FontFeatureSettingsBy turns OpenType features of the font on or off, as
// in FontFeatureSettingsBy(value.Literal(`"liga" 0`)).
func FontFeatureSettingsBy(val value.Value) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{string(fontFeatureSettingsProp): val.Value()}
	}
}
