package theme

// TailwindColors adds the eight colour scales of Tailwind CSS v4 that
// Radix Colors has no match for: emerald, fuchsia, rose, zinc, neutral,
// stone, mist and taupe. Each has Tailwind's eleven steps, 50, 100 to 900
// in hundreds, and 950, in OKLCH, and no alpha or dark forms. The default
// theme uses them, and custom themes can too:
//
//	CreateTheme("mine", RadixColors(), TailwindColors(), ...)
//
// Unlike the Radix scales, a Tailwind scale is not split into roles: 500
// is the middle of the scale, 50 the lightest and 950 the darkest.
//
// The values are those of Tailwind CSS v4, copyright (c) Tailwind Labs,
// Inc., used under the MIT License; see NOTICE in this directory.
func TailwindColors() ThemeParam {
	return func(t *Theme) {
		for _, color := range tailwindColors {
			color(t)
		}
	}
}

// tailwindColors holds the values of the Tailwind CSS v4 palettes, unchanged.
var tailwindColors = []ThemeParam{
	ColorEmerald(50, "oklch(97.9% 0.021 166.113)"),
	ColorEmerald(100, "oklch(95% 0.052 163.051)"),
	ColorEmerald(200, "oklch(90.5% 0.093 164.15)"),
	ColorEmerald(300, "oklch(84.5% 0.143 164.978)"),
	ColorEmerald(400, "oklch(76.5% 0.177 163.223)"),
	ColorEmerald(500, "oklch(69.6% 0.17 162.48)"),
	ColorEmerald(600, "oklch(59.6% 0.145 163.225)"),
	ColorEmerald(700, "oklch(50.8% 0.118 165.612)"),
	ColorEmerald(800, "oklch(43.2% 0.095 166.913)"),
	ColorEmerald(900, "oklch(37.8% 0.077 168.94)"),
	ColorEmerald(950, "oklch(26.2% 0.051 172.552)"),

	ColorFuchsia(50, "oklch(97.7% 0.017 320.058)"),
	ColorFuchsia(100, "oklch(95.2% 0.037 318.852)"),
	ColorFuchsia(200, "oklch(90.3% 0.076 319.62)"),
	ColorFuchsia(300, "oklch(83.3% 0.145 321.434)"),
	ColorFuchsia(400, "oklch(74% 0.238 322.16)"),
	ColorFuchsia(500, "oklch(66.7% 0.295 322.15)"),
	ColorFuchsia(600, "oklch(59.1% 0.293 322.896)"),
	ColorFuchsia(700, "oklch(51.8% 0.253 323.949)"),
	ColorFuchsia(800, "oklch(45.2% 0.211 324.591)"),
	ColorFuchsia(900, "oklch(40.1% 0.17 325.612)"),
	ColorFuchsia(950, "oklch(29.3% 0.136 325.661)"),

	ColorRose(50, "oklch(96.9% 0.015 12.422)"),
	ColorRose(100, "oklch(94.1% 0.03 12.58)"),
	ColorRose(200, "oklch(89.2% 0.058 10.001)"),
	ColorRose(300, "oklch(81% 0.117 11.638)"),
	ColorRose(400, "oklch(71.2% 0.194 13.428)"),
	ColorRose(500, "oklch(64.5% 0.246 16.439)"),
	ColorRose(600, "oklch(58.6% 0.253 17.585)"),
	ColorRose(700, "oklch(51.4% 0.222 16.935)"),
	ColorRose(800, "oklch(45.5% 0.188 13.697)"),
	ColorRose(900, "oklch(41% 0.159 10.272)"),
	ColorRose(950, "oklch(27.1% 0.105 12.094)"),

	ColorZinc(50, "oklch(98.5% 0 none)"),
	ColorZinc(100, "oklch(96.7% 0.001 286.375)"),
	ColorZinc(200, "oklch(92% 0.004 286.32)"),
	ColorZinc(300, "oklch(87.1% 0.006 286.286)"),
	ColorZinc(400, "oklch(70.5% 0.015 286.067)"),
	ColorZinc(500, "oklch(55.2% 0.016 285.938)"),
	ColorZinc(600, "oklch(44.2% 0.017 285.786)"),
	ColorZinc(700, "oklch(37% 0.013 285.805)"),
	ColorZinc(800, "oklch(27.4% 0.006 286.033)"),
	ColorZinc(900, "oklch(21% 0.006 285.885)"),
	ColorZinc(950, "oklch(14.1% 0.005 285.823)"),

	ColorNeutral(50, "oklch(98.5% 0 none)"),
	ColorNeutral(100, "oklch(97% 0 none)"),
	ColorNeutral(200, "oklch(92.2% 0 none)"),
	ColorNeutral(300, "oklch(87% 0 none)"),
	ColorNeutral(400, "oklch(70.8% 0 none)"),
	ColorNeutral(500, "oklch(55.6% 0 none)"),
	ColorNeutral(600, "oklch(43.9% 0 none)"),
	ColorNeutral(700, "oklch(37.1% 0 none)"),
	ColorNeutral(800, "oklch(26.9% 0 none)"),
	ColorNeutral(900, "oklch(20.5% 0 none)"),
	ColorNeutral(950, "oklch(14.5% 0 none)"),

	ColorStone(50, "oklch(98.5% 0.001 106.423)"),
	ColorStone(100, "oklch(97% 0.001 106.424)"),
	ColorStone(200, "oklch(92.3% 0.003 48.717)"),
	ColorStone(300, "oklch(86.9% 0.005 56.366)"),
	ColorStone(400, "oklch(70.9% 0.01 56.259)"),
	ColorStone(500, "oklch(55.3% 0.013 58.071)"),
	ColorStone(600, "oklch(44.4% 0.011 73.639)"),
	ColorStone(700, "oklch(37.4% 0.01 67.558)"),
	ColorStone(800, "oklch(26.8% 0.007 34.298)"),
	ColorStone(900, "oklch(21.6% 0.006 56.043)"),
	ColorStone(950, "oklch(14.7% 0.004 49.25)"),

	ColorMist(50, "oklch(98.7% 0.002 197.1)"),
	ColorMist(100, "oklch(96.3% 0.002 197.1)"),
	ColorMist(200, "oklch(92.5% 0.005 214.3)"),
	ColorMist(300, "oklch(87.2% 0.007 219.6)"),
	ColorMist(400, "oklch(72.3% 0.014 214.4)"),
	ColorMist(500, "oklch(56% 0.021 213.5)"),
	ColorMist(600, "oklch(45% 0.017 213.2)"),
	ColorMist(700, "oklch(37.8% 0.015 216)"),
	ColorMist(800, "oklch(27.5% 0.011 216.9)"),
	ColorMist(900, "oklch(21.8% 0.008 223.9)"),
	ColorMist(950, "oklch(14.8% 0.004 228.8)"),

	ColorTaupe(50, "oklch(98.6% 0.002 67.8)"),
	ColorTaupe(100, "oklch(96% 0.002 17.2)"),
	ColorTaupe(200, "oklch(92.2% 0.005 34.3)"),
	ColorTaupe(300, "oklch(86.8% 0.007 39.5)"),
	ColorTaupe(400, "oklch(71.4% 0.014 41.2)"),
	ColorTaupe(500, "oklch(54.7% 0.021 43.1)"),
	ColorTaupe(600, "oklch(43.8% 0.017 39.3)"),
	ColorTaupe(700, "oklch(36.7% 0.016 35.7)"),
	ColorTaupe(800, "oklch(26.8% 0.011 36.5)"),
	ColorTaupe(900, "oklch(21.4% 0.009 43.1)"),
	ColorTaupe(950, "oklch(14.7% 0.004 49.3)"),
}
