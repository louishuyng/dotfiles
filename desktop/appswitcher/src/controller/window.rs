use std::ptr::NonNull;

use block2::RcBlock;
use objc2::rc::Retained;
use objc2::{DefinedClass, MainThreadOnly};
use objc2_app_kit::{
    NSAnimatablePropertyContainer, NSAnimationContext, NSAppearance, NSAppearanceCustomization,
    NSAppearanceNameAqua, NSAppearanceNameDarkAqua, NSEvent, NSScreen, NSTextView, NSWorkspace,
};
use objc2_foundation::{NSMouseInRect, NSPoint, ns_string};
use objc2_quartz_core::{CAMediaTimingFunction, kCAMediaTimingFunctionEaseOut};

use super::{Mode, Switcher};
use crate::text::{font, styled};
use crate::themes::Theme;
use crate::views::Drag;
use crate::{scan, settings};

/// How close the panel centre must be to a centre line of the screen to snap to it.
const SNAP: f64 = 14.0;

impl Switcher {
    pub(super) fn show(&self) {
        let state = self.ivars();
        let ui = &state.ui;
        *state.apps.borrow_mut() = scan::scan_applications();
        state.mode.set(Mode::Apps);
        ui.search.setStringValue(ns_string!(""));
        self.apply_theme(self.saved_theme());
        self.refilter();

        let Some(screen) = self
            .screen_under_mouse()
            .or_else(|| NSScreen::mainScreen(self.mtm()))
        else {
            return;
        };
        let origin = self.saved_origin(&screen);
        let reduce_motion = NSWorkspace::sharedWorkspace().accessibilityDisplayShouldReduceMotion();

        let lift = if reduce_motion { 0.0 } else { 8.0 };
        ui.panel
            .setFrameOrigin(NSPoint::new(origin.x, origin.y + lift));
        ui.panel
            .setAlphaValue(if reduce_motion { 1.0 } else { 0.0 });
        // The replacement only asks the front app to yield, so the panel could open without focus.
        #[allow(deprecated)]
        self.app().activateIgnoringOtherApps(true);
        ui.panel.makeKeyAndOrderFront(None);
        ui.panel.makeFirstResponder(Some(&ui.search));
        // Selecting before the first layout scrolls against a zero-height clip view; start from the top instead.
        ui.root.layoutSubtreeIfNeeded();
        ui.table.scrollPoint(NSPoint::ZERO);
        self.tint_cursor(state.theme.get());
        if reduce_motion {
            return;
        }
        let panel = ui.panel.clone();
        let fade_in = RcBlock::new(move |context: NonNull<NSAnimationContext>| {
            // SAFETY: AppKit passes a live context.
            let context = unsafe { context.as_ref() };
            // SAFETY: a constant string exported by QuartzCore.
            let ease_out = unsafe { kCAMediaTimingFunctionEaseOut };
            context.setDuration(0.12);
            context.setTimingFunction(Some(&CAMediaTimingFunction::functionWithName(ease_out)));
            panel.animator().setAlphaValue(1.0);
            panel.animator().setFrameOrigin(origin);
        });
        NSAnimationContext::runAnimationGroup(&fade_in);
    }

    pub(super) fn hide(&self) {
        self.close_actions();
        self.ivars().ui.guides.orderOut(None);
        self.ivars().ui.panel.orderOut(None);
        // Hand focus back to whatever was frontmost; a launch activates its own target anyway.
        if self.app().isActive() {
            self.app().hide(None);
        }
    }

    pub(super) fn apply_theme(&self, theme: Theme) {
        let state = self.ivars();
        let ui = &state.ui;
        let mtm = self.mtm();
        state.theme.set(theme);
        let (bg, muted) = (theme.bg(), theme.muted());
        // SAFETY: both are constant strings exported by AppKit.
        let (dark, light) = unsafe { (NSAppearanceNameDarkAqua, NSAppearanceNameAqua) };
        let name = if theme.dark { dark } else { light };
        ui.panel
            .setAppearance(NSAppearance::appearanceNamed(name).as_deref());

        // The theme tints the glass instead of painting over it, so the desktop still shows through.
        // 0.7, not lighter: clear glass takes on what is behind it, and over a white page a weak
        // tint left dark-theme labels unreadable.
        if let Some(glass) = ui.glass.get() {
            glass.setTintColor(Some(&bg.colorWithAlphaComponent(0.7)));
        } else if let Some(layer) = ui.root.layer() {
            layer.setBackgroundColor(Some(&bg.colorWithAlphaComponent(0.45).CGColor()));
        }
        ui.search.setTextColor(Some(&theme.text()));
        ui.no_match.setTextColor(Some(&muted));
        ui.appearance_hint
            .setHidden(state.mode.get() != Mode::Themes);
        ui.appearance_hint.setAttributedStringValue(&styled(
            &format!("{}  ⇥", settings::appearance().name()),
            &font(12.0, false, mtm),
            &muted,
        ));
        self.tint_cursor(theme);
        let placeholder = match state.mode.get() {
            Mode::Apps => "Apps…",
            Mode::Themes => "Themes…",
        };
        ui.search.setPlaceholderAttributedString(Some(&styled(
            placeholder,
            &font(17.0, false, mtm),
            &muted,
        )));
        if let Some(layer) = ui.actions_box.layer() {
            layer.setBackgroundColor(Some(&bg.colorWithAlphaComponent(0.97).CGColor()));
            layer.setBorderColor(Some(&muted.colorWithAlphaComponent(0.35).CGColor()));
        }
        if self.actions_open() {
            self.render_actions();
        }
        // Reloading drops the selection, which the arrow keys and ↵ start from.
        let selected = ui.table.selectedRowIndexes();
        ui.table.reloadData();
        ui.table
            .selectRowIndexes_byExtendingSelection(&selected, false);
    }

    /// Follows a macOS light/dark switch while the panel is open.
    pub(super) fn follow_system(&self) {
        let state = self.ivars();
        if !state.ui.panel.isVisible() {
            return;
        }
        match state.mode.get() {
            Mode::Themes => self.select(state.ui.table.selectedRow()),
            Mode::Apps => self.apply_theme(self.saved_theme()),
        }
    }

    fn tint_cursor(&self, theme: Theme) {
        let editor = self.ivars().ui.search.currentEditor();
        if let Some(editor) = editor.and_then(|editor| editor.downcast::<NSTextView>().ok()) {
            editor.setInsertionPointColor(Some(&theme.accent()));
        }
    }

    fn screen_under_mouse(&self) -> Option<Retained<NSScreen>> {
        let mouse = NSEvent::mouseLocation();
        NSScreen::screens(self.mtm())
            .iter()
            .find(|screen| NSMouseInRect(mouse, screen.frame(), false))
    }

    fn saved_origin(&self, screen: &NSScreen) -> NSPoint {
        let center = settings::center();
        let (full, visible) = (screen.frame(), screen.visibleFrame());
        let size = self.ivars().ui.panel.frame().size;
        let x = full.origin.x + full.size.width * center.x - size.width / 2.0;
        let y = full.origin.y + full.size.height * center.y - size.height / 2.0;
        // Not `clamp`: it panics when the panel is larger than the screen.
        NSPoint::new(
            x.max(visible.min().x).min(visible.max().x - size.width),
            y.max(visible.min().y).min(visible.max().y - size.height),
        )
    }

    pub(super) fn dragged(&self, drag: Drag) {
        let state = self.ivars();
        match drag {
            Drag::Began => {
                state.drag_origin.set(state.ui.panel.frame().origin);
                state.ui.guide_view.set_theme(state.theme.get());
            }
            Drag::Moved(delta) => self.drag_to(delta),
            Drag::Ended => self.save_position(),
        }
    }

    fn drag_to(&self, delta: NSPoint) {
        let ui = &self.ivars().ui;
        let Some(screen) = self.screen_under_mouse() else {
            return;
        };
        let full = screen.frame();
        let size = ui.panel.frame().size;
        let start = self.ivars().drag_origin.get();
        let mut origin = NSPoint::new(start.x + delta.x, start.y + delta.y);
        let dx = origin.x + size.width / 2.0 - full.mid().x;
        let dy = origin.y + size.height / 2.0 - full.mid().y;
        let (snap_x, snap_y) = (dx.abs() < SNAP, dy.abs() < SNAP);
        if snap_x {
            origin.x -= dx;
        }
        if snap_y {
            origin.y -= dy;
        }
        ui.panel.setFrameOrigin(origin);

        if ui.guides.frame() != full {
            ui.guides.setFrame_display(full, false);
        }
        ui.guide_view.set_snapped(snap_x, snap_y);
        if !ui.guides.isVisible() {
            ui.guides.orderFront(None);
        }
    }

    fn save_position(&self) {
        let ui = &self.ivars().ui;
        ui.guides.orderOut(None);
        let Some(screen) = ui.panel.screen() else {
            return;
        };
        let (full, center) = (screen.frame(), ui.panel.frame().mid());
        settings::set_center(NSPoint::new(
            (center.x - full.origin.x) / full.size.width,
            (center.y - full.origin.y) / full.size.height,
        ));
    }
}
