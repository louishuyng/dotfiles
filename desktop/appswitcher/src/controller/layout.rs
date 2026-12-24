use std::cell::OnceCell;

use objc2::rc::Retained;
use objc2::runtime::ProtocolObject;
use objc2::{DefinedClass, MainThreadMarker, MainThreadOnly, Message, available, sel};
use objc2_app_kit::{
    NSAccessibility, NSAutoresizingMaskOptions, NSBackingStoreType, NSColor, NSFocusRingType,
    NSGlassEffectView, NSGlassEffectViewStyle, NSLayoutAttribute, NSLayoutConstraint,
    NSPopUpMenuWindowLevel, NSScrollView, NSScrollerStyle, NSShadow, NSStackView,
    NSStatusWindowLevel, NSTableColumn, NSTableView, NSTableViewStyle, NSTextField,
    NSUserInterfaceLayoutOrientation, NSView, NSVisualEffectBlendingMode, NSVisualEffectMaterial,
    NSVisualEffectState, NSVisualEffectView, NSWindow, NSWindowCollectionBehavior,
    NSWindowStyleMask,
};
use objc2_foundation::{NSArray, NSEdgeInsets, NSRect, NSSize, ns_string};

use super::Switcher;
use crate::text::font;
use crate::views::{DragView, GuideView, Panel};

const CORNER: f64 = 18.0;

pub struct Ui {
    pub panel: Retained<Panel>,
    pub root: Retained<DragView>,
    pub glass: OnceCell<Retained<NSGlassEffectView>>,
    /// Transparent full-screen window that shows the snap guides.
    pub guides: Retained<NSWindow>,
    pub guide_view: Retained<GuideView>,
    pub search: Retained<NSTextField>,
    pub table: Retained<NSTableView>,
    pub no_match: Retained<NSTextField>,
    pub appearance_hint: Retained<NSTextField>,
    pub actions_box: Retained<NSView>,
    pub actions_stack: Retained<NSStackView>,
}

impl Ui {
    pub fn new(mtm: MainThreadMarker) -> Ui {
        // SAFETY: the window is never closed, which would release it twice.
        let guides = unsafe {
            NSWindow::initWithContentRect_styleMask_backing_defer(
                NSWindow::alloc(mtm),
                NSRect::ZERO,
                NSWindowStyleMask::Borderless,
                NSBackingStoreType::Buffered,
                false,
            )
        };
        Ui {
            panel: Panel::new(NSSize::new(560.0, 520.0), mtm),
            root: DragView::new(mtm),
            glass: OnceCell::new(),
            guides,
            guide_view: GuideView::new(mtm),
            search: NSTextField::new(mtm),
            table: NSTableView::new(mtm),
            no_match: NSTextField::labelWithString(ns_string!("No matches"), mtm),
            appearance_hint: NSTextField::labelWithString(ns_string!(""), mtm),
            actions_box: NSView::new(mtm),
            actions_stack: NSStackView::new(mtm),
        }
    }
}

impl Switcher {
    pub(super) fn build_ui(&self) {
        self.build_windows();
        self.build_background();
        self.build_list();
        self.build_actions_box();
        self.place_views();
    }

    fn build_windows(&self) {
        let ui = &self.ivars().ui;
        let everywhere = NSWindowCollectionBehavior::CanJoinAllSpaces
            | NSWindowCollectionBehavior::FullScreenAuxiliary
            | NSWindowCollectionBehavior::Transient;

        ui.panel.setOpaque(false);
        ui.panel.setBackgroundColor(Some(&NSColor::clearColor()));
        ui.panel.setHasShadow(true);
        ui.panel.setLevel(NSPopUpMenuWindowLevel);
        ui.panel.setCollectionBehavior(everywhere);
        ui.panel.setHidesOnDeactivate(false);
        ui.panel.setDelegate(Some(ProtocolObject::from_ref(self)));
        let this = self.retain();
        ui.panel.on_key(move |key| this.shortcut(key));

        ui.guides.setOpaque(false);
        ui.guides.setBackgroundColor(Some(&NSColor::clearColor()));
        ui.guides.setIgnoresMouseEvents(true);
        ui.guides.setLevel(NSStatusWindowLevel);
        ui.guides.setCollectionBehavior(everywhere);
        ui.guides.setContentView(Some(&ui.guide_view));
    }

    fn build_background(&self) {
        let ui = &self.ivars().ui;
        let mtm = self.mtm();
        ui.root.setWantsLayer(true);
        if let Some(layer) = ui.root.layer() {
            layer.setCornerRadius(CORNER);
        }
        ui.root.setFrame(ui.panel.contentLayoutRect());
        ui.root.setAutoresizingMask(
            NSAutoresizingMaskOptions::ViewWidthSizable
                | NSAutoresizingMaskOptions::ViewHeightSizable,
        );
        if available!(macos = 26.0) {
            let glass = NSGlassEffectView::new(mtm);
            glass.setCornerRadius(CORNER);
            glass.setStyle(NSGlassEffectViewStyle::Clear);
            glass.setContentView(Some(&ui.root));
            ui.panel.setContentView(Some(&glass));
            let _ = ui.glass.set(glass);
        } else {
            let blur = NSVisualEffectView::new(mtm);
            blur.setMaterial(NSVisualEffectMaterial::HUDWindow);
            blur.setBlendingMode(NSVisualEffectBlendingMode::BehindWindow);
            blur.setState(NSVisualEffectState::Active);
            blur.setWantsLayer(true);
            if let Some(layer) = blur.layer() {
                layer.setCornerRadius(CORNER);
                layer.setMasksToBounds(true);
            }
            blur.addSubview(&ui.root);
            ui.panel.setContentView(Some(&blur));
        }
        let this = self.retain();
        ui.root.on_drag(move |drag| this.dragged(drag));
    }

    fn build_list(&self) {
        let ui = &self.ivars().ui;
        let mtm = self.mtm();
        ui.search.setBordered(false);
        ui.search.setDrawsBackground(false);
        ui.search.setFocusRingType(NSFocusRingType::None);
        ui.search.setFont(Some(&font(17.0, false, mtm)));
        // SAFETY: the switcher outlives the field, which does not retain its delegate.
        unsafe { ui.search.setDelegate(Some(ProtocolObject::from_ref(self))) };
        if let Some(cell) = ui.search.cell() {
            cell.setScrollable(true);
        }
        ui.search.setAccessibilityLabel(Some(ns_string!("Search")));

        let column =
            NSTableColumn::initWithIdentifier(NSTableColumn::alloc(mtm), ns_string!("main"));
        ui.table.addTableColumn(&column);
        ui.table.setHeaderView(None);
        ui.table.setBackgroundColor(&NSColor::clearColor());
        ui.table.setRowHeight(50.0);
        ui.table.setIntercellSpacing(NSSize::ZERO);
        ui.table.setStyle(NSTableViewStyle::Plain);
        ui.table.setRefusesFirstResponder(true);
        // SAFETY: the switcher outlives the table, which retains none of these, and it defines `clicked`.
        unsafe {
            ui.table.setDataSource(Some(ProtocolObject::from_ref(self)));
            ui.table.setDelegate(Some(ProtocolObject::from_ref(self)));
            ui.table.setTarget(Some(self));
            ui.table.setAction(Some(sel!(clicked)));
        }
        ui.no_match.setFont(Some(&font(14.0, false, mtm)));
        ui.appearance_hint.setFont(Some(&font(12.0, false, mtm)));
    }

    fn build_actions_box(&self) {
        let ui = &self.ivars().ui;
        ui.actions_box.setWantsLayer(true);
        ui.actions_box.setShadow(Some(&NSShadow::new()));
        if let Some(layer) = ui.actions_box.layer() {
            layer.setCornerRadius(12.0);
            layer.setBorderWidth(1.0);
            layer.setShadowOpacity(0.35);
            layer.setShadowRadius(16.0);
            layer.setShadowOffset(NSSize::new(0.0, -4.0));
        }
        ui.actions_box.setHidden(true);

        let stack = &ui.actions_stack;
        stack.setOrientation(NSUserInterfaceLayoutOrientation::Vertical);
        stack.setAlignment(NSLayoutAttribute::Leading);
        stack.setSpacing(2.0);
        stack.setEdgeInsets(NSEdgeInsets {
            top: 10.0,
            left: 6.0,
            bottom: 6.0,
            right: 6.0,
        });
        stack.setTranslatesAutoresizingMaskIntoConstraints(false);
        ui.actions_box.addSubview(stack);
    }

    #[rustfmt::skip]
    fn place_views(&self) {
        let ui = &self.ivars().ui;
        let scroll = NSScrollView::new(self.mtm());
        scroll.setDocumentView(Some(&ui.table));
        scroll.setDrawsBackground(false);
        scroll.setHasVerticalScroller(true);
        scroll.setScrollerStyle(NSScrollerStyle::Overlay);

        let (root, search, hint) = (&ui.root, &ui.search, &ui.appearance_hint);
        let (actions, stack) = (&ui.actions_box, &ui.actions_stack);
        let views: [&NSView; 5] = [search, &scroll, &ui.no_match, hint, actions];
        for view in views {
            view.setTranslatesAutoresizingMaskIntoConstraints(false);
            root.addSubview(view);
        }
        NSLayoutConstraint::activateConstraints(&NSArray::from_retained_slice(&[
            search.topAnchor().constraintEqualToAnchor_constant(&root.topAnchor(), 30.0),
            search.leadingAnchor().constraintEqualToAnchor_constant(&root.leadingAnchor(), 36.0),
            search.trailingAnchor().constraintEqualToAnchor_constant(&root.trailingAnchor(), -36.0),
            scroll.topAnchor().constraintEqualToAnchor_constant(&search.bottomAnchor(), 18.0),
            scroll.leadingAnchor().constraintEqualToAnchor(&root.leadingAnchor()),
            scroll.trailingAnchor().constraintEqualToAnchor(&root.trailingAnchor()),
            scroll.bottomAnchor().constraintEqualToAnchor_constant(&root.bottomAnchor(), -14.0),
            ui.no_match.leadingAnchor().constraintEqualToAnchor(&search.leadingAnchor()),
            ui.no_match.topAnchor().constraintEqualToAnchor_constant(&scroll.topAnchor(), 14.0),
            hint.trailingAnchor().constraintEqualToAnchor_constant(&root.trailingAnchor(), -36.0),
            hint.centerYAnchor().constraintEqualToAnchor(&search.centerYAnchor()),
            actions.trailingAnchor().constraintEqualToAnchor_constant(&root.trailingAnchor(), -20.0),
            actions.bottomAnchor().constraintEqualToAnchor_constant(&root.bottomAnchor(), -20.0),
            actions.widthAnchor().constraintEqualToConstant(300.0),
            stack.topAnchor().constraintEqualToAnchor(&actions.topAnchor()),
            stack.bottomAnchor().constraintEqualToAnchor(&actions.bottomAnchor()),
            stack.leadingAnchor().constraintEqualToAnchor(&actions.leadingAnchor()),
            stack.trailingAnchor().constraintEqualToAnchor(&actions.trailingAnchor()),
        ]));
    }
}
