# Icon set licenses

Every module under `icons/` embeds SVG files from a third-party icon project.
The SVGs are **not** covered by the gomix license; each set keeps its upstream
license, reproduced in `icons/<set>/LICENSE`. Sets whose license requires
attribution or carries extra conditions also have an `icons/<set>/NOTICE`.

"Version" is the upstream release or commit the embedded files were matched
against (file names, and where noted byte-for-byte content). "Default branch"
means the files match the upstream default branch as of the October 2025
import but no exact release could be pinned.

| Set | Upstream project | URL | License (SPDX) | Version / commit | Notes |
| --- | --- | --- | --- | --- | --- |
| `ant-design-icons` | Ant Design Icons | https://github.com/ant-design/ant-design-icons | MIT | Default branch (4.x; exact release not determined) | |
| `bootstrap-icons` | Bootstrap Icons | https://github.com/twbs/icons | MIT | v1.13.1 (file set identical) | |
| `box-icons` | Boxicons | https://github.com/box-icons/boxicons (formerly `atisawd/boxicons`) | MIT | 2.1.4 (byte-identical to legacy `master` branch) | `logos` icons depict third-party trademarks. |
| `circum-icons` | Circum Icons | https://github.com/Klarr-Agency/Circum-Icons | MPL-2.0 | ~v2.0.0 (same 285 icons; file names differ in case, content not byte-compared) | MPL-2.0 is file-level copyleft: modified versions of these SVG files must stay under MPL-2.0 and be made available in source form. |
| `css.gg` | css.gg | https://github.com/astrit/css.gg | MIT | 2.1.1 (all 704 SVGs byte-identical) | Upstream says releases from 2.1.2 onward use a restrictive custom license (non-commercial, no derivatives). **Do not update past 2.1.1 without legal review.** See NOTICE. |
| `devicons` | Devicons | https://github.com/vorillaz/devicons | MIT | 1.8.0 (byte-identical to legacy `master` branch) | 1.8.0 ships no license file; MIT is stated in its README. LICENSE combines that statement with the MIT text from upstream's current LICENSE, which has no copyright line. Logos are third-party trademarks. |
| `eva-icons` | Eva Icons | https://github.com/akveo/eva-icons | MIT | 1.1.3 (default branch) | |
| `feather` | Feather | https://github.com/feathericons/feather | MIT | v4.29.2 (byte-identical) | |
| `flat-color-icons` | Flat Color Icons (Icons8) | https://github.com/icons8/flat-color-icons | MIT OR LicenseRef-Good-Boy | 1.0.2 (byte-identical) | Upstream offers MIT or the "Good Boy License" but ships no MIT text or copyright line (package.json: `MIT OR Good-Boy`, author Icons8). See NOTICE. |
| `fluentui-system-icons` | Fluent UI System Icons (Microsoft) | https://github.com/microsoft/fluentui-system-icons | MIT | Default branch (exact release not determined) | |
| `fontawesome-5` | Font Awesome Free 5 | https://github.com/FortAwesome/Font-Awesome | CC-BY-4.0 | 5.15.4 (byte-identical) | Icons CC BY 4.0 (attribution required; keep the embedded SVG comments). Brand icons are trademarks of their owners. See NOTICE. |
| `fontawesome-6` | Font Awesome Free 6 | https://github.com/FortAwesome/Font-Awesome | CC-BY-4.0 | 6.7.2 (byte-identical) | Same as above. See NOTICE. |
| `game-icons` | Game-icons.net | https://github.com/game-icons/icons | CC-BY-3.0 (some CC0-1.0) | commit `b659ba7` (2025-05-04) (file set identical) | Attribution per author required; NOTICE lists the author of every icon. Icons by Viscious Speed and Zeromancer are CC0. The SVGs are modified (background removed, recolored). |
| `govicons` | Gov Icons (540) | https://github.com/540co/govicons | OFL-1.1 | 1.6.0 (byte-identical to `develop`) | Upstream gives no copyright line. See NOTICE. |
| `grommet-icons` | Grommet Icons (HPE) | https://github.com/grommet/grommet-icons | Apache-2.0 | v4.14.0 (file set identical) | Copyright Hewlett Packard Enterprise Development LP. See NOTICE. |
| `heroicons` | Heroicons | https://github.com/tailwindlabs/heroicons | MIT | v2.2.0 (24px outline and solid; file set identical) | |
| `icomoon-free` | IcoMoon Free | https://github.com/Keyamoon/IcoMoon-Free | CC-BY-4.0 (upstream: CC BY 4.0 or GPL) | Default branch, commit `d85f38e` (byte-identical) | Redistributed under the CC BY 4.0 option; attribution required. Upstream names "GPL" without a version. See NOTICE. |
| `iconoir` | Iconoir | https://github.com/iconoir-icons/iconoir | MIT | v7.11.0 (file set identical) | |
| `iconpark` | IconPark (ByteDance) | https://github.com/bytedance/IconPark | Apache-2.0 | Default branch (byte-identical to `master`) | Copyright 2019-present Bytedance Inc. |
| `icons8-line-awesome` | Line Awesome (Icons8) | https://github.com/icons8/line-awesome | MIT OR LicenseRef-Good-Boy | Default branch (byte-identical to `master`) | Brand icons are trademarks of their owners; icon names follow Font Awesome Free 5.11.2. |
| `line-icons` | Lineicons (free set) | https://github.com/LineiconsHQ/Lineicons | MIT | Default branch (byte-identical to `main`) | |
| `lucide` | Lucide | https://github.com/lucide-icons/lucide | ISC (plus MIT for icons derived from Feather) | 0.545.0 (file set identical) | |
| `octicons` | Octicons (GitHub Primer) | https://github.com/primer/octicons | MIT | ~v19.19.0 (one size per icon; not an exact match) | |
| `phospor` | Phosphor Icons | https://github.com/phosphor-icons/core | MIT | 2.1.1 (file set identical) | Directory name is misspelled ("phospor"). |
| `radix-icons` | Radix Icons | https://github.com/radix-ui/icons | MIT | Default branch (332 of 347 icons match `main`) | **Needs review:** 15 icons were not found upstream (see below). |
| `remix-icon` | Remix Icon | https://github.com/Remix-Design/RemixIcon | Apache-2.0 | v4.7.0 (file set identical) | Upstream moved to the custom "Remix Icon License v1.0" in January 2026 (forbids competing icon libraries and standalone icon distribution). v4.7.0 was released under Apache-2.0. **Do not update past v4.8.0 without legal review.** |
| `simple-icons` | Simple Icons | https://github.com/simple-icons/simple-icons | CC0-1.0 | 15.16.1 (file set identical) | CC0 covers the SVG files only. The brands shown are trademarks of their owners. See NOTICE (upstream disclaimer). |
| `simple-line-icons` | Simple Line Icons | https://github.com/thesabbir/simple-line-icons | MIT | 2.5.5 (byte-identical) | |
| `tabler-icons` | Tabler Icons | https://github.com/tabler/tabler-icons | MIT | v3.35.0 (file set identical) | |
| `themify-icons` | Themify Icons | https://github.com/lykmapipo/themify-icons (mirror of https://themify.me/themify-icons) | OFL-1.1 (font; SVG license not stated) | Default branch (same files; line endings differ) | **Needs review:** upstream gives a license for the font (OFL 1.1) and for the code (MIT), but none for the SVG files. See NOTICE. |
| `typicons` | Typicons | https://github.com/stephenhutchings/typicons.font | CC-BY-SA-4.0 (artwork), OFL-1.1 (font) | 2.1.2 (byte-identical) | ShareAlike: modified icons must be shared under CC BY-SA 4.0. Attribution required. See NOTICE. |
| `vscode-icons` | Codicons (Microsoft) | https://github.com/microsoft/vscode-codicons | CC-BY-4.0 | v0.0.41 (byte-identical) | Attribution required. This set is not the "vscode-icons" extension project. See NOTICE. |
| `weather-icons` | Weather Icons | https://github.com/erikflowers/weather-icons | OFL-1.1 | 2.0.12 (byte-identical) | Upstream ships no license file. LICENSE reproduces the README statement plus the OFL text. See NOTICE. |
| `zondicons` | Zondicons | https://github.com/dukestreetstudio/zondicons | MIT | 0.1.0 (byte-identical to `master`) | |

## Needs review

- **radix-icons**: these 15 icons are not in the upstream `radix-ui/icons`
  repository (checked `main`, `3.1.0` and `icons/fix-tree-shaking`): `align-center`,
  `align-end`, `align-horizontal-centers`, `align-start`, `align-stretch`,
  `align-vertical-centers`, `dot-solid`, `drawing-pin-solid`, `inner-shadow`,
  `justify-center`, `justify-end`, `justify-start`, `justify-stretch`,
  `outer-shadow`, `sewing-pin-solid`. Their source and license have not been
  verified.
- **themify-icons**: upstream gives no explicit license for the SVG files.
  The font is SIL OFL 1.1 and the code is MIT.
- **game-icons**: `infinity` and `salmon` come from upstream's
  `various-artists` folder, which names no individual author.
- **flat-color-icons**: the MIT option is declared, but upstream provides no
  MIT text or copyright line.

## Upstream licenses that changed after the embedded version

- **css.gg**: 2.1.2 and later use a restrictive custom license. The embedded
  2.1.1 files are MIT.
- **remix-icon**: releases after January 2026 use the Remix Icon License v1.0.
  The embedded v4.7.0 files are Apache-2.0.

Check the upstream license again before updating any set.
