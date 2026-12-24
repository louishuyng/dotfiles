use std::ptr;

use block2::RcBlock;
use objc2::runtime::Sel;
use objc2::{DefinedClass, Message, sel};
use objc2_app_kit::{NSEvent, NSEventMask, NSEventModifierFlags};

use super::{Mode, Switcher};
use crate::settings;
use crate::views::flags;

impl Switcher {
    /// ⌃j/⌃k and ⌘k never reach the field editor as commands, so catch them before dispatch.
    pub(super) fn monitor_keys(&self) {
        let this = self.retain();
        let handler = RcBlock::new(move |event: ptr::NonNull<NSEvent>| {
            // SAFETY: AppKit passes a live event.
            if this.handle_key(unsafe { event.as_ref() }) {
                ptr::null_mut()
            } else {
                event.as_ptr()
            }
        });
        // SAFETY: the handler returns the event it was given, or null to swallow it.
        let monitor = unsafe {
            NSEvent::addLocalMonitorForEventsMatchingMask_handler(NSEventMask::KeyDown, &handler)
        };
        // The monitor lives as long as the process.
        std::mem::forget(monitor);
    }

    fn handle_key(&self, event: &NSEvent) -> bool {
        if !self.ivars().ui.panel.isKeyWindow() {
            return false;
        }
        let key = event
            .charactersIgnoringModifiers()
            .map(|key| key.to_string());
        match (flags(event), key.as_deref()) {
            (NSEventModifierFlags::Control, Some("j")) => self.move_by(1),
            (NSEventModifierFlags::Control, Some("k")) => self.move_by(-1),
            (NSEventModifierFlags::Command, Some("k")) => {
                if self.actions_open() {
                    self.close_actions();
                } else {
                    self.open_actions();
                }
            }
            _ => return false,
        }
        true
    }

    /// Runs a key command from the search field; false hands it back to the field.
    pub(super) fn run_command(&self, command: Sel) -> bool {
        let menu = self.actions_open();
        if command == sel!(moveUp:) {
            self.move_by(-1);
        } else if command == sel!(moveDown:) {
            self.move_by(1);
        } else if command == sel!(insertNewline:) && menu {
            self.run_action();
        } else if command == sel!(insertNewline:) {
            if let Some(row) = self.selected() {
                self.activate(&row);
            }
        } else if command == sel!(cancelOperation:) && menu {
            self.close_actions();
        } else if command == sel!(cancelOperation:) {
            match self.ivars().mode.get() {
                Mode::Themes => self.set_mode(Mode::Apps),
                Mode::Apps => self.hide(),
            }
        } else if command == sel!(insertTab:) && !menu && self.ivars().mode.get() == Mode::Themes {
            settings::set_appearance(settings::appearance().next());
            self.select(self.ivars().ui.table.selectedRow());
        } else {
            return false;
        }
        true
    }

    fn move_by(&self, delta: isize) {
        if self.actions_open() {
            self.move_action(delta);
        } else {
            self.step(delta);
        }
    }

    /// ⌘, opens the themes and ⌘1-9 opens the nth app.
    pub(super) fn shortcut(&self, key: &str) {
        let mode = self.ivars().mode.get();
        match key.parse::<usize>() {
            Ok(nth) if mode == Mode::Apps => {
                if let Some(row) = self.nth_item(nth - 1) {
                    self.activate(&row);
                }
            }
            Ok(_) => {}
            Err(_) if mode == Mode::Themes => self.set_mode(Mode::Apps),
            Err(_) => self.set_mode(Mode::Themes),
        }
    }
}
