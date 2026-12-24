use objc2::rc::Retained;
use objc2_foundation::{NSArray, NSNumber, NSPoint, NSString, NSUserDefaults, ns_string};

use crate::fuzzy::composed;
use crate::themes::{Appearance, FAMILIES};

fn store() -> Retained<NSUserDefaults> {
    NSUserDefaults::standardUserDefaults()
}

fn set_string(value: &str, key: &NSString) {
    // SAFETY: a string is a valid property-list value.
    unsafe { store().setObject_forKey(Some(&NSString::from_str(value)), key) };
}

pub fn family() -> String {
    store()
        .stringForKey(ns_string!("family"))
        .map_or_else(|| FAMILIES[0].name.to_owned(), |name| name.to_string())
}

pub fn set_family(name: &str) {
    set_string(name, ns_string!("family"));
}

pub fn appearance() -> Appearance {
    store()
        .stringForKey(ns_string!("appearance"))
        .map_or(Appearance::Auto, |name| {
            Appearance::parse(&name.to_string())
        })
}

pub fn set_appearance(appearance: Appearance) {
    set_string(appearance.name(), ns_string!("appearance"));
}

/// Bundle paths on the Top Shelf.
pub fn pins() -> Vec<String> {
    store()
        .stringArrayForKey(ns_string!("pins"))
        .map(|pins| pins.iter().map(|pin| composed(&pin.to_string())).collect())
        .unwrap_or_default()
}

pub fn set_pins(pins: &[String]) {
    let pins: Vec<_> = pins.iter().map(|pin| NSString::from_str(pin)).collect();
    let pins = NSArray::from_retained_slice(&pins);
    // SAFETY: an array of strings is a valid property-list value.
    unsafe { store().setObject_forKey(Some(&pins), ns_string!("pins")) };
}

/// The panel centre in fractions of the screen, so it carries across displays of any size.
pub fn center() -> NSPoint {
    let number = |key, default| {
        store()
            .objectForKey(key)
            .and_then(|value| value.downcast::<NSNumber>().ok())
            .map_or(default, |value| value.doubleValue())
    };
    NSPoint::new(
        number(ns_string!("centerX"), 0.5),
        number(ns_string!("centerY"), 0.58),
    )
}

pub fn set_center(center: NSPoint) {
    store().setDouble_forKey(center.x, ns_string!("centerX"));
    store().setDouble_forKey(center.y, ns_string!("centerY"));
}
