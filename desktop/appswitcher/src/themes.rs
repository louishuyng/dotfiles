use objc2::rc::Retained;
use objc2_app_kit::{NSAppearanceNameAqua, NSAppearanceNameDarkAqua, NSApplication, NSColor};
use objc2_foundation::NSArray;

/// A resolved palette for one appearance.
#[derive(Clone, Copy)]
pub struct Theme {
    pub dark: bool,
    bg: u32,
    text: u32,
    muted: u32,
    /// `None` follows the accent colour chosen in System Settings.
    accent: Option<u32>,
}

impl Theme {
    pub fn bg(&self) -> Retained<NSColor> {
        hex(self.bg)
    }

    pub fn text(&self) -> Retained<NSColor> {
        hex(self.text)
    }

    pub fn muted(&self) -> Retained<NSColor> {
        hex(self.muted)
    }

    pub fn accent(&self) -> Retained<NSColor> {
        self.accent.map_or_else(NSColor::controlAccentColor, hex)
    }
}

fn hex(rgb: u32) -> Retained<NSColor> {
    let channel = |shift: u32| f64::from((rgb >> shift) & 0xff) / 255.0;
    NSColor::colorWithSRGBRed_green_blue_alpha(channel(16), channel(8), channel(0), 1.0)
}

/// A theme family ships both appearances; which one shows depends on [`Appearance`].
pub struct Family {
    pub name: &'static str,
    pub dark: Theme,
    pub light: Theme,
}

/// Palettes: bg, text, muted, accent.
const fn family(name: &'static str, dark: [u32; 4], light: [u32; 4]) -> Family {
    Family {
        name,
        dark: palette(true, dark),
        light: palette(false, light),
    }
}

const fn palette(dark: bool, [bg, text, muted, accent]: [u32; 4]) -> Theme {
    Theme {
        dark,
        bg,
        text,
        muted,
        accent: Some(accent),
    }
}

const SYSTEM: Family = Family {
    name: "System",
    dark: Theme {
        dark: true,
        bg: 0x1c1c1e,
        text: 0xf2f2f7,
        muted: 0x8e8e93,
        accent: None,
    },
    light: Theme {
        dark: false,
        bg: 0xf6f6f8,
        text: 0x1d1d1f,
        muted: 0x8e8e93,
        accent: None,
    },
};

#[rustfmt::skip]
pub static FAMILIES: [Family; 14] = [
    SYSTEM,
    family("Catppuccin", [0x1e1e2e, 0xcdd6f4, 0x6c7086, 0xcba6f7], [0xeff1f5, 0x4c4f69, 0x9ca0b0, 0x8839ef]),
    family("Tokyo Night", [0x1a1b26, 0xc0caf5, 0x565f89, 0x7aa2f7], [0xe1e2e7, 0x3760bf, 0x8990b3, 0x2e7de9]),
    family("Gruvbox", [0x282828, 0xebdbb2, 0x928374, 0xfabd2f], [0xfbf1c7, 0x3c3836, 0x928374, 0xb57614]),
    family("Nord", [0x2e3440, 0xeceff4, 0x616e88, 0x88c0d0], [0xeceff4, 0x2e3440, 0x7b88a1, 0x5e81ac]),
    family("Dracula", [0x282a36, 0xf8f8f2, 0x6272a4, 0xbd93f9], [0xfffbeb, 0x1f1f1f, 0x6c664b, 0x644ac9]),
    family("Rosé Pine", [0x191724, 0xe0def4, 0x6e6a86, 0xebbcba], [0xfaf4ed, 0x575279, 0x9893a5, 0xd7827e]),
    family("Solarized", [0x002b36, 0x93a1a1, 0x586e75, 0xb58900], [0xfdf6e3, 0x586e75, 0x93a1a1, 0xb58900]),
    family("One", [0x282c34, 0xabb2bf, 0x5c6370, 0x61afef], [0xfafafa, 0x383a42, 0xa0a1a7, 0x4078f2]),
    family("Everforest", [0x2d353b, 0xd3c6aa, 0x859289, 0xa7c080], [0xfdf6e3, 0x5c6a72, 0x939f91, 0x8da101]),
    family("Kanagawa", [0x1f1f28, 0xdcd7ba, 0x727169, 0x7e9cd8], [0xf2ecbc, 0x545464, 0x8a8980, 0x4d699b]),
    family("GitHub", [0x0d1117, 0xe6edf3, 0x7d8590, 0x2f81f7], [0xffffff, 0x1f2328, 0x656d76, 0x0969da]),
    family("Ayu", [0x0b0e14, 0xbfbdb6, 0x565b66, 0xe6b450], [0xfcfcfc, 0x5c6166, 0x8a9199, 0xfa8d3e]),
    family("Phosphor", [0x0b0e0d, 0xc6d0f5, 0x696a6d, 0x00ff41], [0xf2f7f2, 0x1b2a1f, 0x6b7a6e, 0x008f2a]),
];

impl Family {
    pub fn named(name: &str) -> &'static Family {
        FAMILIES
            .iter()
            .find(|family| family.name == name)
            .unwrap_or(&FAMILIES[0])
    }
}

#[derive(Clone, Copy, Debug, PartialEq)]
pub enum Appearance {
    Auto,
    Dark,
    Light,
}

impl Appearance {
    pub fn parse(name: &str) -> Appearance {
        match name {
            "dark" => Appearance::Dark,
            "light" => Appearance::Light,
            _ => Appearance::Auto,
        }
    }

    pub fn name(self) -> &'static str {
        match self {
            Appearance::Auto => "auto",
            Appearance::Dark => "dark",
            Appearance::Light => "light",
        }
    }

    pub fn next(self) -> Appearance {
        match self {
            Appearance::Auto => Appearance::Dark,
            Appearance::Dark => Appearance::Light,
            Appearance::Light => Appearance::Auto,
        }
    }

    pub fn pick(self, family: &Family, app: &NSApplication) -> Theme {
        match self {
            Appearance::Dark => family.dark,
            Appearance::Light => family.light,
            Appearance::Auto if system_is_dark(app) => family.dark,
            Appearance::Auto => family.light,
        }
    }
}

fn system_is_dark(app: &NSApplication) -> bool {
    // SAFETY: both are constant strings exported by AppKit.
    let (dark, light) = unsafe { (NSAppearanceNameDarkAqua, NSAppearanceNameAqua) };
    app.effectiveAppearance()
        .bestMatchFromAppearancesWithNames(&NSArray::from_slice(&[dark, light]))
        .is_some_and(|name| *name == *dark)
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::collections::HashSet;

    #[test]
    fn family_names_are_unique() {
        let names: HashSet<_> = FAMILIES.iter().map(|family| family.name).collect();
        assert_eq!(names.len(), FAMILIES.len());
    }

    #[test]
    fn every_family_has_a_dark_and_a_light_palette() {
        assert!(
            FAMILIES
                .iter()
                .all(|family| family.dark.dark && !family.light.dark)
        );
    }

    #[test]
    fn unknown_family_falls_back_to_system() {
        assert_eq!(Family::named("nope").name, "System");
    }

    #[test]
    fn appearance_cycles_and_round_trips() {
        assert_eq!(Appearance::Light.next(), Appearance::Auto);
        for appearance in [Appearance::Auto, Appearance::Dark, Appearance::Light] {
            assert_eq!(Appearance::parse(appearance.name()), appearance);
        }
    }
}
