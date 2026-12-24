use std::cmp::Ordering;
use std::collections::HashMap;

use block2::RcBlock;
use objc2::DefinedClass;
use objc2_app_kit::{NSRunningApplication, NSWorkspace, NSWorkspaceOpenConfiguration};
use objc2_foundation::{NSError, NSIndexSet, NSInteger, NSMutableIndexSet, NSString};

use super::{Mode, Switcher};
use crate::fuzzy::fuzzy_match;
use crate::scan::{self, AppEntry};
use crate::settings;
use crate::themes::{FAMILIES, Family};

#[derive(Clone)]
pub struct Row {
    pub title: String,
    pub hits: Vec<usize>,
    pub item: Item,
}

#[derive(Clone)]
pub enum Item {
    Header,
    App(AppEntry),
    Theme(&'static Family),
}

impl Row {
    fn header(title: &str) -> Row {
        Row {
            title: title.to_owned(),
            hits: Vec::new(),
            item: Item::Header,
        }
    }

    fn app(app: AppEntry, hits: Vec<usize>) -> Row {
        Row {
            title: app.name.clone(),
            hits,
            item: Item::App(app),
        }
    }

    pub fn app_entry(&self) -> Option<&AppEntry> {
        match &self.item {
            Item::App(app) => Some(app),
            _ => None,
        }
    }

    pub fn is_header(&self) -> bool {
        matches!(self.item, Item::Header)
    }
}

impl Switcher {
    pub(super) fn refilter(&self) {
        let state = self.ivars();
        let query = state.ui.search.stringValue().to_string();
        let empty = query.trim().is_empty();

        if state.mode.get() == Mode::Themes {
            state.rows.replace(theme_rows(&query));
            state.ui.table.reloadData();
            let saved = settings::family();
            let current = FAMILIES.iter().position(|family| family.name == saved);
            self.select(if empty {
                current.unwrap_or(0) as NSInteger
            } else {
                0
            });
            return;
        }

        let rows = if empty {
            self.all_apps()
        } else {
            self.matching_apps(&query)
        };
        // An empty query skips the frontmost app, so opening the panel and ↵ flips back like alt-tab.
        let front = if empty { scan::front_path() } else { None };
        let mut items = rows.iter().enumerate().filter(|(_, row)| !row.is_header());
        let first = items.clone().next();
        let target = items
            .find(|(_, row)| {
                front.is_none() || row.app_entry().map(|app| &app.path) != front.as_ref()
            })
            .or(first)
            .map_or(0, |(i, _)| i);
        state.rows.replace(rows);
        state.ui.table.reloadData();
        self.select(target as NSInteger);
    }

    /// The Top Shelf by name, then every other app by recent use and name.
    fn all_apps(&self) -> Vec<Row> {
        let state = self.ivars();
        let mru = state.mru.borrow();
        let rank = ranks(&mru);
        let pins = settings::pins();
        let (mut pinned, mut rest): (Vec<_>, Vec<_>) = state
            .apps
            .borrow()
            .iter()
            .cloned()
            .partition(|app| pins.contains(&app.path));
        pinned.sort_by(by_name);
        let recent = |app: &AppEntry| rank.get(app.path.as_str()).copied().unwrap_or(usize::MAX);
        rest.sort_by(|a, b| recent(a).cmp(&recent(b)).then_with(|| by_name(a, b)));

        let plain = |apps: Vec<AppEntry>| apps.into_iter().map(|app| Row::app(app, Vec::new()));
        if pinned.is_empty() {
            return plain(rest).collect();
        }
        [Row::header("Top Shelf")]
            .into_iter()
            .chain(plain(pinned))
            .chain([Row::header("Apps")])
            .chain(plain(rest))
            .collect()
    }

    fn matching_apps(&self, query: &str) -> Vec<Row> {
        let state = self.ivars();
        let mru = state.mru.borrow();
        let rank = ranks(&mru);
        let pins = settings::pins();
        let mut found: Vec<(i64, Row)> = state
            .apps
            .borrow()
            .iter()
            .filter_map(|app| {
                let matched = fuzzy_match(query, &app.name)?;
                let recent = if rank.contains_key(app.path.as_str()) {
                    15
                } else {
                    0
                };
                let pinned = if pins.contains(&app.path) { 20 } else { 0 };
                Some((
                    matched.score + recent + pinned,
                    Row::app(app.clone(), matched.hits),
                ))
            })
            .collect();
        found.sort_by_key(|(score, _)| std::cmp::Reverse(*score));
        found.into_iter().map(|(_, row)| row).collect()
    }

    pub(super) fn row(&self, i: NSInteger) -> Option<Row> {
        self.ivars()
            .rows
            .borrow()
            .get(usize::try_from(i).ok()?)
            .cloned()
    }

    pub(super) fn selected(&self) -> Option<Row> {
        self.row(self.ivars().ui.table.selectedRow())
    }

    /// The nth row that is not a section title.
    pub(super) fn nth_item(&self, n: usize) -> Option<Row> {
        self.ivars()
            .rows
            .borrow()
            .iter()
            .filter(|row| !row.is_header())
            .nth(n)
            .cloned()
    }

    pub(super) fn is_header(&self, i: NSInteger) -> bool {
        self.row(i).is_some_and(|row| row.is_header())
    }

    pub(super) fn step(&self, delta: isize) {
        let mut i = self.ivars().ui.table.selectedRow() + delta;
        while self.is_header(i) {
            i += delta;
        }
        if self.row(i).is_some() {
            self.select(i);
        }
    }

    pub(super) fn select(&self, i: NSInteger) {
        let state = self.ivars();
        let table = &state.ui.table;
        let count = state.rows.borrow().len() as NSInteger;
        state.ui.no_match.setHidden(count > 0);
        if count == 0 {
            return;
        }
        let i = i.clamp(0, count - 1);
        let old = table.selectedRow();
        table.selectRowIndexes_byExtendingSelection(
            &NSIndexSet::indexSetWithIndex(i as usize),
            false,
        );
        table.scrollRowToVisible(i);
        if self.is_header(i - 1) {
            table.scrollRowToVisible(i - 1); // keep the section title in view
        }
        let changed = NSMutableIndexSet::indexSetWithIndex(i as usize);
        if (0..count).contains(&old) {
            changed.addIndex(old as usize);
        }
        table.reloadDataForRowIndexes_columnIndexes(&changed, &NSIndexSet::indexSetWithIndex(0));
        if let Some(Row {
            item: Item::Theme(family),
            ..
        }) = self.row(i)
        {
            self.apply_theme(settings::appearance().pick(family, &self.app())); // live preview
        }
    }

    pub(super) fn select_app(&self, path: &str) {
        let is_app = |row: &Row| row.app_entry().is_some_and(|app| app.path == path);
        let found = self.ivars().rows.borrow().iter().position(is_app);
        if let Some(i) = found {
            self.select(i as NSInteger);
        }
    }

    pub(super) fn activate(&self, row: &Row) {
        match &row.item {
            Item::Header => {}
            Item::Theme(family) => {
                settings::set_family(family.name);
                self.set_mode(Mode::Apps);
            }
            Item::App(app) => {
                self.hide();
                let options = NSWorkspaceOpenConfiguration::configuration();
                options.setActivates(true);
                let path = app.path.clone();
                let done =
                    RcBlock::new(move |_: *mut NSRunningApplication, error: *mut NSError| {
                        // SAFETY: the error is null or live for the duration of the call.
                        if let Some(error) = unsafe { error.as_ref() } {
                            crate::log(&format!("failed to open {path}: {error}"));
                        }
                    });
                NSWorkspace::sharedWorkspace()
                    .openApplicationAtURL_configuration_completionHandler(
                        &app.url(),
                        &options,
                        Some(&done),
                    );
            }
        }
    }
}

fn theme_rows(query: &str) -> Vec<Row> {
    FAMILIES
        .iter()
        .filter_map(|family| {
            let hits = fuzzy_match(query, family.name)?.hits;
            Some(Row {
                title: family.name.to_owned(),
                hits,
                item: Item::Theme(family),
            })
        })
        .collect()
}

fn ranks(mru: &[String]) -> HashMap<&str, usize> {
    mru.iter()
        .enumerate()
        .map(|(i, path)| (path.as_str(), i))
        .collect()
}

fn by_name(a: &AppEntry, b: &AppEntry) -> Ordering {
    NSString::from_str(&a.name)
        .localizedCaseInsensitiveCompare(&NSString::from_str(&b.name))
        .into()
}
