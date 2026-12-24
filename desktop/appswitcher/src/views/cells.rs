use block2::RcBlock;
use objc2::rc::Retained;
use objc2::runtime::Bool;
use objc2::{DefinedClass, MainThreadMarker, MainThreadOnly, define_class, msg_send};
use objc2_app_kit::{
    NSBezierPath, NSGraphicsContext, NSImage, NSImageView, NSLayoutConstraint,
    NSLayoutConstraintOrientation, NSLayoutPriorityRequired, NSLineBreakMode, NSTableCellView,
    NSTableRowView, NSTextField, NSView,
};
use objc2_foundation::{NSArray, NSObjectProtocol, NSPoint, NSRect, NSSize, ns_string};

use crate::themes::Family;

define_class!(
    #[unsafe(super(NSTableRowView))]
    #[thread_kind = MainThreadOnly]
    pub struct RowView;

    impl RowView {
        // The accent text colour shows the selection instead.
        #[unsafe(method(drawSelectionInRect:))]
        fn draw_selection(&self, _dirty: NSRect) {}
    }

    unsafe impl NSObjectProtocol for RowView {}
);

impl RowView {
    pub fn new(mtm: MainThreadMarker) -> Retained<Self> {
        let this = Self::alloc(mtm).set_ivars(());
        // SAFETY: this is the designated initialiser, called with its documented types.
        unsafe { msg_send![super(this), initWithFrame: NSRect::ZERO] }
    }
}

pub struct CellIvars {
    pub icon: Retained<NSImageView>,
    pub name: Retained<NSTextField>,
    pub mark: Retained<NSTextField>,
}

define_class!(
    #[unsafe(super(NSTableCellView))]
    #[thread_kind = MainThreadOnly]
    #[ivars = CellIvars]
    pub struct Cell;

    unsafe impl NSObjectProtocol for Cell {}
);

impl Cell {
    pub fn new(mtm: MainThreadMarker) -> Retained<Self> {
        let this = Self::alloc(mtm).set_ivars(CellIvars {
            icon: NSImageView::new(mtm),
            name: NSTextField::labelWithString(ns_string!(""), mtm),
            mark: NSTextField::labelWithString(ns_string!(""), mtm),
        });
        // SAFETY: this is the designated initialiser, called with its documented types.
        let cell: Retained<Self> = unsafe { msg_send![super(this), initWithFrame: NSRect::ZERO] };
        let CellIvars { icon, name, mark } = cell.ivars();
        for view in [&***icon, &***name, &***mark] {
            view.setTranslatesAutoresizingMaskIntoConstraints(false);
            cell.addSubview(view);
        }
        // SAFETY: both views are subviews of the cell, so they live as long as it does.
        unsafe {
            cell.setImageView(Some(icon));
            cell.setTextField(Some(name));
        }
        name.setLineBreakMode(NSLineBreakMode::ByTruncatingTail);
        mark.setContentCompressionResistancePriority_forOrientation(
            NSLayoutPriorityRequired,
            NSLayoutConstraintOrientation::Horizontal,
        );
        NSLayoutConstraint::activateConstraints(&NSArray::from_retained_slice(&[
            icon.leadingAnchor()
                .constraintEqualToAnchor_constant(&cell.leadingAnchor(), 36.0),
            icon.centerYAnchor()
                .constraintEqualToAnchor(&cell.centerYAnchor()),
            icon.widthAnchor().constraintEqualToConstant(28.0),
            icon.heightAnchor().constraintEqualToConstant(28.0),
            name.leadingAnchor()
                .constraintEqualToAnchor_constant(&icon.trailingAnchor(), 22.0),
            name.centerYAnchor()
                .constraintEqualToAnchor(&cell.centerYAnchor()),
            mark.leadingAnchor()
                .constraintGreaterThanOrEqualToAnchor_constant(&name.trailingAnchor(), 8.0),
            mark.trailingAnchor()
                .constraintEqualToAnchor_constant(&cell.trailingAnchor(), -36.0),
            mark.centerYAnchor()
                .constraintEqualToAnchor(&cell.centerYAnchor()),
        ]));
        cell
    }

    pub fn parts(&self) -> &CellIvars {
        self.ivars()
    }
}

define_class!(
    #[unsafe(super(NSTableCellView))]
    #[thread_kind = MainThreadOnly]
    #[ivars = Retained<NSTextField>]
    pub struct HeaderCell;

    unsafe impl NSObjectProtocol for HeaderCell {}
);

impl HeaderCell {
    pub fn new(mtm: MainThreadMarker) -> Retained<Self> {
        let label = NSTextField::labelWithString(ns_string!(""), mtm);
        let this = Self::alloc(mtm).set_ivars(label.clone());
        // SAFETY: this is the designated initialiser, called with its documented types.
        let cell: Retained<Self> = unsafe { msg_send![super(this), initWithFrame: NSRect::ZERO] };
        label.setTranslatesAutoresizingMaskIntoConstraints(false);
        cell.addSubview(&label);
        NSLayoutConstraint::activateConstraints(&NSArray::from_retained_slice(&[
            label
                .leadingAnchor()
                .constraintEqualToAnchor_constant(&cell.leadingAnchor(), 36.0),
            label
                .bottomAnchor()
                .constraintEqualToAnchor_constant(&cell.bottomAnchor(), -6.0),
        ]));
        cell
    }

    pub fn label(&self) -> &NSTextField {
        self.ivars()
    }
}

define_class!(
    /// One row of the ⌘K box; it knows which action a click on it runs.
    #[unsafe(super(NSView))]
    #[thread_kind = MainThreadOnly]
    #[ivars = usize]
    pub struct ActionRow;

    unsafe impl NSObjectProtocol for ActionRow {}
);

impl ActionRow {
    pub fn new(index: usize, mtm: MainThreadMarker) -> Retained<Self> {
        let this = Self::alloc(mtm).set_ivars(index);
        // SAFETY: this is the designated initialiser, called with its documented types.
        unsafe { msg_send![super(this), initWithFrame: NSRect::ZERO] }
    }

    pub fn index(&self) -> usize {
        *self.ivars()
    }
}

/// Left half dark palette, right half light palette.
pub fn swatch(family: &'static Family) -> Retained<NSImage> {
    let draw = RcBlock::new(move |r: NSRect| {
        let inner = NSRect::new(
            NSPoint::new(r.origin.x + 1.0, r.origin.y + 1.0),
            NSSize::new(r.size.width - 2.0, r.size.height - 2.0),
        );
        let outline = NSBezierPath::bezierPathWithRoundedRect_xRadius_yRadius(inner, 6.0, 6.0);
        NSGraphicsContext::saveGraphicsState_class();
        outline.addClip();
        for (theme, x) in [(family.dark, r.origin.x), (family.light, r.mid().x)] {
            theme.bg().setFill();
            NSBezierPath::fillRect(NSRect::new(
                NSPoint::new(x, r.origin.y),
                NSSize::new(r.size.width / 2.0, r.size.height),
            ));
            theme.accent().setFill();
            NSBezierPath::bezierPathWithOvalInRect(NSRect::new(
                NSPoint::new(x + 3.0, r.mid().y - 4.0),
                NSSize::new(8.0, 8.0),
            ))
            .fill();
        }
        NSGraphicsContext::restoreGraphicsState_class();
        family.dark.muted().colorWithAlphaComponent(0.6).setStroke();
        outline.stroke();
        Bool::YES
    });
    NSImage::imageWithSize_flipped_drawingHandler(NSSize::new(28.0, 28.0), false, &draw)
}
