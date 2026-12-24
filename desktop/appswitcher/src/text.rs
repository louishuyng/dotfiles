use objc2::runtime::AnyObject;
use objc2::{AnyThread, MainThreadMarker, rc::Retained};
use objc2_app_kit::{
    NSColor, NSFont, NSFontAttributeName, NSFontManager, NSFontTraitMask, NSFontWeightRegular,
    NSFontWeightSemibold, NSForegroundColorAttributeName,
};
use objc2_foundation::{
    NSAttributedString, NSAttributedStringKey, NSDictionary, NSMutableAttributedString, NSRange,
    NSString, ns_string,
};

use crate::fuzzy::characters;

pub fn font(size: f64, bold: bool, mtm: MainThreadMarker) -> Retained<NSFont> {
    let installed = [
        ns_string!("JetBrainsMono Nerd Font"),
        ns_string!("JetBrainsMonoNL Nerd Font"),
        ns_string!("JetBrains Mono"),
    ]
    .into_iter()
    .find_map(|name| NSFont::fontWithName_size(name, size));
    match installed {
        Some(font) if bold => NSFontManager::sharedFontManager(mtm)
            .convertFont_toHaveTrait(&font, NSFontTraitMask::BoldFontMask),
        Some(font) => font,
        None => {
            // SAFETY: both are constant numbers exported by AppKit.
            let (regular, semibold) = unsafe { (NSFontWeightRegular, NSFontWeightSemibold) };
            NSFont::monospacedSystemFontOfSize_weight(size, if bold { semibold } else { regular })
        }
    }
}

pub fn styled(text: &str, font: &NSFont, color: &NSColor) -> Retained<NSAttributedString> {
    // SAFETY: the attribute values have the types their keys require.
    unsafe {
        NSAttributedString::initWithString_attributes(
            NSAttributedString::alloc(),
            &NSString::from_str(text),
            Some(&attributes(font, color)),
        )
    }
}

/// Like [`styled`], with the characters at `hits` in their own font and colour.
pub fn highlighted(
    text: &str,
    hits: &[usize],
    (font, color): (&NSFont, &NSColor),
    (hit_font, hit_color): (&NSFont, &NSColor),
) -> Retained<NSMutableAttributedString> {
    let out = NSMutableAttributedString::initWithAttributedString(
        NSMutableAttributedString::alloc(),
        &styled(text, font, color),
    );
    let hit_style = attributes(hit_font, hit_color);
    let mut at = 0;
    for (i, character) in characters(text).iter().enumerate() {
        let length = character.encode_utf16().count();
        if hits.contains(&i) {
            // SAFETY: the range lies inside the text and the values have the types their keys require.
            unsafe { out.setAttributes_range(Some(&hit_style), NSRange::new(at, length)) };
        }
        at += length;
    }
    out
}

fn attributes(
    font: &NSFont,
    color: &NSColor,
) -> Retained<NSDictionary<NSAttributedStringKey, AnyObject>> {
    // SAFETY: both are constant strings exported by AppKit.
    let keys = unsafe { [NSFontAttributeName, NSForegroundColorAttributeName] };
    NSDictionary::from_slices(&keys, &[font.as_ref(), color.as_ref()])
}
