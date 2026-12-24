use std::ptr::NonNull;

use block2::RcBlock;
use objc2::rc::Retained;
use objc2::{DefinedClass, MainThreadOnly, Message, sel};
use objc2_app_kit::{
    NSAccessibility, NSAccessibilityButtonRole, NSBeep, NSClickGestureRecognizer, NSColor, NSImage,
    NSImageView, NSLayoutConstraint, NSTextField, NSView, NSWorkspace,
};
use objc2_foundation::{
    NSArray, NSDictionary, NSError, NSObjectNSThreadPerformAdditions, NSString, NSURL,
};

use super::{Mode, Switcher};
use crate::scan::{self, AppEntry};
use crate::settings;
use crate::text::font;
use crate::views::ActionRow;

#[derive(Clone, Copy, PartialEq)]
enum Action {
    Pin,
    Unpin,
    Uninstall,
}

impl Action {
    fn title(self) -> &'static str {
        match self {
            Action::Pin => "Pin to Top Shelf",
            Action::Unpin => "Take Off the Top Shelf",
            Action::Uninstall => "Uninstall…",
        }
    }

    fn symbol(self) -> &'static str {
        match self {
            Action::Pin => "pin",
            Action::Unpin => "pin.slash",
            Action::Uninstall => "trash",
        }
    }
}

/// The ⌘K box: what can be done with one app.
#[derive(Clone, Default)]
pub struct ActionMenu {
    app: Option<AppEntry>,
    actions: Vec<Action>,
    selected: usize,
    /// Trashing needs a second ↵ so a stray keypress can't remove an app.
    armed: bool,
}

impl Switcher {
    pub(super) fn actions_open(&self) -> bool {
        !self.ivars().ui.actions_box.isHidden()
    }

    pub(super) fn open_actions(&self) {
        let state = self.ivars();
        if state.mode.get() != Mode::Apps {
            return;
        }
        let Some(app) = self.selected().and_then(|row| row.app_entry().cloned()) else {
            return;
        };
        let pinned = settings::pins().contains(&app.path);
        let mut actions = vec![if pinned { Action::Unpin } else { Action::Pin }];
        if can_uninstall(&app.path) {
            actions.push(Action::Uninstall);
        }
        state.menu.replace(ActionMenu {
            app: Some(app),
            actions,
            selected: 0,
            armed: false,
        });
        state.ui.actions_box.setHidden(false);
        self.render_actions();
    }

    pub(super) fn close_actions(&self) {
        self.ivars().ui.actions_box.setHidden(true);
        self.ivars().menu.borrow_mut().armed = false;
    }

    pub(super) fn move_action(&self, delta: isize) {
        let mut menu = self.ivars().menu.borrow_mut();
        let last = menu.actions.len().saturating_sub(1);
        menu.selected = menu.selected.saturating_add_signed(delta).min(last);
        menu.armed = false;
        drop(menu);
        self.render_actions();
    }

    pub(super) fn click_action(&self, click: &NSClickGestureRecognizer) {
        let row = click
            .view()
            .and_then(|view| view.downcast::<ActionRow>().ok());
        if let Some(row) = row {
            self.ivars().menu.borrow_mut().selected = row.index();
            self.run_action();
        }
    }

    pub(super) fn run_action(&self) {
        let menu = self.ivars().menu.borrow().clone();
        let (Some(app), Some(&action)) = (menu.app, menu.actions.get(menu.selected)) else {
            return;
        };
        if action == Action::Uninstall && !menu.armed {
            self.ivars().menu.borrow_mut().armed = true;
            self.render_actions();
            return;
        }
        self.close_actions();
        match action {
            Action::Pin | Action::Unpin => self.toggle_pin(&app.path),
            Action::Uninstall => self.uninstall(&app),
        }
    }

    pub(super) fn render_actions(&self) {
        let state = self.ivars();
        let stack = &state.ui.actions_stack;
        let mtm = self.mtm();
        for view in stack.arrangedSubviews() {
            view.removeFromSuperview();
        }
        let menu = state.menu.borrow().clone();
        let name = menu.app.map(|app| app.name).unwrap_or_default();
        let title = NSTextField::labelWithString(&NSString::from_str(&name), mtm);
        title.setFont(Some(&font(11.0, false, mtm)));
        title.setTextColor(Some(&state.theme.get().muted()));
        stack.addArrangedSubview(&title);
        stack.setCustomSpacing_afterView(8.0, &title);
        title
            .leadingAnchor()
            .constraintEqualToAnchor_constant(&stack.leadingAnchor(), 16.0)
            .setActive(true);

        for (i, action) in menu.actions.into_iter().enumerate() {
            self.add_action_row(i, action, i == menu.selected, menu.armed);
        }
    }

    fn add_action_row(&self, index: usize, action: Action, selected: bool, armed: bool) {
        let mtm = self.mtm();
        let theme = self.ivars().theme.get();
        let danger = action == Action::Uninstall;
        let color = match (danger, selected) {
            (true, _) => NSColor::systemRedColor(),
            (false, true) => theme.accent(),
            (false, false) => theme.text(),
        };
        let label = if armed && danger {
            "Press ↵ again to trash it"
        } else {
            action.title()
        };
        let label = NSString::from_str(label);

        let row = ActionRow::new(index, mtm);
        row.setWantsLayer(true);
        if let Some(layer) = row.layer() {
            layer.setCornerRadius(8.0);
            let highlight = selected.then(|| theme.text().colorWithAlphaComponent(0.08).CGColor());
            layer.setBackgroundColor(highlight.as_deref());
        }
        // SAFETY: the switcher outlives the row and defines `actionClicked:`.
        let click = unsafe {
            NSClickGestureRecognizer::initWithTarget_action(
                NSClickGestureRecognizer::alloc(mtm),
                Some(self),
                Some(sel!(actionClicked:)),
            )
        };
        row.addGestureRecognizer(&click);
        // SAFETY: a constant string exported by AppKit.
        row.setAccessibilityRole(Some(unsafe { NSAccessibilityButtonRole }));
        row.setAccessibilityLabel(Some(&label));

        let symbol = NSString::from_str(action.symbol());
        let image = NSImage::imageWithSystemSymbolName_accessibilityDescription(&symbol, None);
        let icon = NSImageView::imageViewWithImage(&image.unwrap_or_default(), mtm);
        icon.setContentTintColor(Some(&color));
        let text = NSTextField::labelWithString(&label, mtm);
        text.setFont(Some(&font(13.0, selected, mtm)));
        text.setTextColor(Some(&color));
        let views: [&NSView; 2] = [&icon, &text];
        for view in views {
            view.setTranslatesAutoresizingMaskIntoConstraints(false);
            row.addSubview(view);
        }
        let stack = &self.ivars().ui.actions_stack;
        stack.addArrangedSubview(&row);
        NSLayoutConstraint::activateConstraints(&NSArray::from_retained_slice(&[
            row.heightAnchor().constraintEqualToConstant(34.0),
            row.leadingAnchor()
                .constraintEqualToAnchor_constant(&stack.leadingAnchor(), 6.0),
            row.trailingAnchor()
                .constraintEqualToAnchor_constant(&stack.trailingAnchor(), -6.0),
            icon.leadingAnchor()
                .constraintEqualToAnchor_constant(&row.leadingAnchor(), 10.0),
            icon.centerYAnchor()
                .constraintEqualToAnchor(&row.centerYAnchor()),
            icon.widthAnchor().constraintEqualToConstant(16.0),
            text.leadingAnchor()
                .constraintEqualToAnchor_constant(&icon.trailingAnchor(), 10.0),
            text.centerYAnchor()
                .constraintEqualToAnchor(&row.centerYAnchor()),
        ]));
    }

    fn toggle_pin(&self, path: &str) {
        let mut pins = settings::pins();
        if pins.iter().any(|pin| pin == path) {
            pins.retain(|pin| pin != path);
        } else {
            pins.push(path.to_owned());
        }
        settings::set_pins(&pins);
        self.refilter();
        self.select_app(path);
    }

    fn uninstall(&self, app: &AppEntry) {
        let workspace = NSWorkspace::sharedWorkspace();
        for running in workspace.runningApplications() {
            if scan::bundle_path(&running).as_ref() == Some(&app.path) {
                running.terminate();
            }
        }
        let this: Retained<Self> = self.retain();
        let path = app.path.clone();
        let done = RcBlock::new(
            move |_: NonNull<NSDictionary<NSURL, NSURL>>, error: *mut NSError| {
                // SAFETY: the error is null or live for the duration of the call.
                if let Some(error) = unsafe { error.as_ref() } {
                    crate::log(&format!("could not trash {path}: {error}"));
                    NSBeep();
                    return;
                }
                // SAFETY: `trashed:` takes a string, and the call moves the work to the main thread.
                unsafe {
                    this.performSelectorOnMainThread_withObject_waitUntilDone(
                        sel!(trashed:),
                        Some(&NSString::from_str(&path)),
                        false,
                    );
                }
            },
        );
        workspace.recycleURLs_completionHandler(
            &NSArray::from_retained_slice(&[app.url()]),
            Some(&done),
        );
    }

    /// Drops an app that is now in the Trash.
    pub(super) fn forget(&self, path: &str) {
        let mut pins = settings::pins();
        pins.retain(|pin| pin != path);
        settings::set_pins(&pins);
        self.ivars()
            .apps
            .borrow_mut()
            .retain(|app| app.path != path);
        self.refilter();
    }
}

/// /System apps are on the sealed system volume and can't be trashed.
fn can_uninstall(path: &str) -> bool {
    !path.starts_with("/System/")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn system_apps_cannot_be_uninstalled() {
        assert!(!can_uninstall("/System/Applications/Notes.app"));
        assert!(can_uninstall("/Applications/Zed.app"));
    }
}
