use std::collections::HashSet;

use objc2::rc::Retained;
use objc2_app_kit::{NSApplicationActivationPolicy, NSRunningApplication, NSWorkspace};
use objc2_foundation::{NSBundle, NSFileManager, NSHomeDirectory, NSString, NSURL};

use crate::fuzzy::composed;

#[derive(Clone)]
pub struct AppEntry {
    pub name: String,
    pub path: String,
}

impl AppEntry {
    pub fn url(&self) -> Retained<NSURL> {
        file_url(&self.path)
    }
}

pub fn scan_applications() -> Vec<AppEntry> {
    let mut scan = Scan {
        own_path: own_path(),
        seen: HashSet::new(),
        found: Vec::new(),
    };
    let home = format!("{}/Applications", NSHomeDirectory());
    let roots = [
        "/Applications",
        "/System/Applications",
        "/System/Applications/Utilities",
        &home,
    ];

    // Two levels deep catches /Applications/Utilities, Setapp, Home Manager Apps, etc.
    for root in roots {
        for item in list(root).iter().filter(|item| !item.starts_with('.')) {
            let path = format!("{root}/{item}");
            if item.ends_with(".app") {
                scan.add(path);
                continue;
            }
            for sub in list(&resolved(&path)) {
                if sub.ends_with(".app") {
                    scan.add(format!("{path}/{sub}"));
                }
            }
        }
    }
    scan.add("/System/Library/CoreServices/Finder.app".to_owned());
    for path in running_paths() {
        scan.add(path);
    }
    scan.found
}

struct Scan {
    own_path: Option<String>,
    seen: HashSet<String>,
    found: Vec<AppEntry>,
}

impl Scan {
    fn add(&mut self, path: String) {
        let real = resolved(&path);
        if self.own_path.as_ref() == Some(&real) || !self.seen.insert(real.clone()) {
            return;
        }
        let name = NSFileManager::defaultManager()
            .displayNameAtPath(&NSString::from_str(&real))
            .to_string()
            .replace(".app", "");
        self.found.push(AppEntry {
            name,
            path: composed(&path),
        });
    }
}

/// Bundle paths of the running apps that show in the Dock.
pub fn running_paths() -> Vec<String> {
    NSWorkspace::sharedWorkspace()
        .runningApplications()
        .iter()
        .filter(|app| app.activationPolicy() == NSApplicationActivationPolicy::Regular)
        .filter_map(|app| bundle_path(&app))
        .collect()
}

pub fn front_path() -> Option<String> {
    bundle_path(&*NSWorkspace::sharedWorkspace().frontmostApplication()?)
}

pub fn bundle_path(app: &NSRunningApplication) -> Option<String> {
    url_path(&*app.bundleURL()?)
}

pub fn own_path() -> Option<String> {
    url_path(&NSBundle::mainBundle().bundleURL())
}

fn url_path(url: &NSURL) -> Option<String> {
    Some(composed(&url.path()?.to_string()))
}

fn file_url(path: &str) -> Retained<NSURL> {
    NSURL::fileURLWithPath(&NSString::from_str(path))
}

fn resolved(path: &str) -> String {
    file_url(path)
        .URLByResolvingSymlinksInPath()
        .and_then(|url| url_path(&url))
        .unwrap_or_else(|| path.to_owned())
}

fn list(folder: &str) -> Vec<String> {
    NSFileManager::defaultManager()
        .contentsOfDirectoryAtPath_error(&NSString::from_str(folder))
        .map(|items| items.iter().map(|item| item.to_string()).collect())
        .unwrap_or_default()
}
