use objc2::rc::Retained;
use objc2::{DefinedClass, DowncastTarget, MainThreadOnly};
use objc2_app_kit::{
    NSAccessibility, NSImage, NSTableView, NSUserInterfaceItemIdentification, NSView, NSWorkspace,
};
use objc2_foundation::{NSInteger, NSSize, NSString, ns_string};

use super::Switcher;
use super::list::{Item, Row};
use crate::settings;
use crate::text::{font, highlighted, styled};
use crate::views::{Cell, HeaderCell, swatch};

impl Switcher {
    pub(super) fn view_for(&self, table: &NSTableView, i: NSInteger) -> Option<Retained<NSView>> {
        let row = self.row(i)?;
        let mtm = self.mtm();
        let theme = self.ivars().theme.get();
        if row.is_header() {
            let id = ns_string!("header");
            let cell = reusable::<HeaderCell>(table, id).unwrap_or_else(|| HeaderCell::new(mtm));
            cell.setIdentifier(Some(id));
            let color = theme.text().colorWithAlphaComponent(0.7);
            let title = styled(&row.title, &font(14.0, true, mtm), &color);
            cell.label().setAttributedStringValue(&title);
            return Some(cell.into_super().into_super());
        }

        let id = ns_string!("cell");
        let cell = reusable::<Cell>(table, id).unwrap_or_else(|| Cell::new(mtm));
        cell.setIdentifier(Some(id));
        let parts = cell.parts();
        parts.icon.setImage(self.icon(&row).as_deref());

        let bold = font(15.0, true, mtm);
        let accent = theme.accent();
        let base = if i == table.selectedRow() {
            accent.clone()
        } else {
            theme.text()
        };
        let title = highlighted(
            &row.title,
            &row.hits,
            (&font(15.0, false, mtm), &base),
            (&bold, &accent),
        );
        parts.name.setAttributedStringValue(&title);
        cell.setAccessibilityLabel(Some(&NSString::from_str(&row.title)));

        let current = matches!(row.item, Item::Theme(family) if family.name == settings::family());
        let mark = if current { "✓" } else { "" };
        parts
            .mark
            .setAttributedStringValue(&styled(mark, &bold, &accent));
        Some(cell.into_super().into_super())
    }

    fn icon(&self, row: &Row) -> Option<Retained<NSImage>> {
        match &row.item {
            Item::Header => None,
            Item::Theme(family) => Some(swatch(family)),
            Item::App(app) => {
                let mut icons = self.ivars().icons.borrow_mut();
                let icon = icons.entry(app.path.clone()).or_insert_with(|| {
                    let path = NSString::from_str(&app.path);
                    let icon = NSWorkspace::sharedWorkspace().iconForFile(&path);
                    icon.setSize(NSSize::new(28.0, 28.0));
                    icon
                });
                Some(icon.clone())
            }
        }
    }
}

fn reusable<T: DowncastTarget>(table: &NSTableView, id: &NSString) -> Option<Retained<T>> {
    // SAFETY: the identifier is a string and no owner is needed to reuse a view.
    let view = unsafe { table.makeViewWithIdentifier_owner(id, None) }?;
    view.downcast::<T>().ok()
}
