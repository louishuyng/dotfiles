//! A keyboard-first app switcher: opens a panel over any space and launches the picked app.

mod controller;
mod fuzzy;
mod scan;
mod settings;
mod text;
mod themes;
mod views;

use objc2::MainThreadMarker;
use objc2::runtime::ProtocolObject;
use objc2_app_kit::{NSApplication, NSApplicationActivationPolicy};
use objc2_foundation::{NSString, ns_string};

fn main() {
    let mtm = MainThreadMarker::new().expect("main runs on the main thread");
    let app = NSApplication::sharedApplication(mtm);
    // The application holds its delegate weakly, so this binding keeps it alive.
    let switcher = controller::Switcher::new(mtm);
    app.setDelegate(Some(ProtocolObject::from_ref(&*switcher)));
    app.setActivationPolicy(NSApplicationActivationPolicy::Accessory);
    app.run();
}

/// Writes to the system log, where a bundled app's stderr does not go.
fn log(message: &str) {
    unsafe extern "C" {
        fn NSLog(format: &NSString, ...);
    }
    let message = NSString::from_str(message);
    // SAFETY: the format takes exactly one object.
    unsafe { NSLog(ns_string!("AppSwitcher: %@"), &*message) };
}
