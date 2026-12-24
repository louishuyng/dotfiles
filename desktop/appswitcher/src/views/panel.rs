use std::cell::{Cell, OnceCell};

use objc2::rc::Retained;
use objc2::{DefinedClass, MainThreadMarker, MainThreadOnly, define_class, msg_send};
use objc2_app_kit::{
    NSBackingStoreType, NSBezierPath, NSEvent, NSEventModifierFlags, NSLineCapStyle, NSPanel,
    NSView, NSWindowStyleMask,
};
use objc2_foundation::{NSObjectProtocol, NSPoint, NSRect, NSSize};

use crate::themes::{FAMILIES, Theme};

type KeyHandler = Box<dyn Fn(&str)>;

#[derive(Default)]
pub struct PanelIvars {
    on_key: OnceCell<KeyHandler>,
}

define_class!(
    #[unsafe(super(NSPanel))]
    #[thread_kind = MainThreadOnly]
    #[ivars = PanelIvars]
    pub struct Panel;

    impl Panel {
        #[unsafe(method(canBecomeKeyWindow))]
        fn can_become_key(&self) -> bool {
            true
        }

        #[unsafe(method(performKeyEquivalent:))]
        fn perform_key_equivalent(&self, event: &NSEvent) -> bool {
            if self.take_key(event) {
                true
            } else {
                // SAFETY: the signature matches the superclass method.
                unsafe { msg_send![super(self), performKeyEquivalent: event] }
            }
        }
    }

    unsafe impl NSObjectProtocol for Panel {}
);

impl Panel {
    pub fn new(size: NSSize, mtm: MainThreadMarker) -> Retained<Self> {
        let this = Self::alloc(mtm).set_ivars(PanelIvars::default());
        // SAFETY: the types match the designated initialiser, and the panel is never closed, which would release it twice.
        unsafe {
            msg_send![
                super(this),
                initWithContentRect: NSRect::new(NSPoint::ZERO, size),
                styleMask: NSWindowStyleMask::Borderless | NSWindowStyleMask::NonactivatingPanel,
                backing: NSBackingStoreType::Buffered,
                defer: false,
            ]
        }
    }

    /// Called with `,` or a digit when it is pressed together with ⌘.
    pub fn on_key(&self, callback: impl Fn(&str) + 'static) {
        let _ = self.ivars().on_key.set(Box::new(callback));
    }

    fn take_key(&self, event: &NSEvent) -> bool {
        let key = event
            .charactersIgnoringModifiers()
            .map(|key| key.to_string());
        let (Some(on_key), Some(key)) = (self.ivars().on_key.get(), key) else {
            return false;
        };
        let taken = flags(event) == NSEventModifierFlags::Command
            && matches!(key.as_bytes(), [b',' | b'1'..=b'9']);
        if taken {
            on_key(&key);
        }
        taken
    }
}

/// The modifiers of a key event, without the device-dependent bits.
pub fn flags(event: &NSEvent) -> NSEventModifierFlags {
    event.modifierFlags() & NSEventModifierFlags::DeviceIndependentFlagsMask
}

pub enum Drag {
    Began,
    /// Distance from where the drag began.
    Moved(NSPoint),
    Ended,
}

#[derive(Default)]
pub struct DragIvars {
    start: Cell<NSPoint>,
    on_drag: OnceCell<Box<dyn Fn(Drag)>>,
}

define_class!(
    /// Panel background that drags the panel itself, so the controller can snap and draw guides.
    #[unsafe(super(NSView))]
    #[thread_kind = MainThreadOnly]
    #[ivars = DragIvars]
    pub struct DragView;

    impl DragView {
        #[unsafe(method(mouseDownCanMoveWindow))]
        fn mouse_down_can_move_window(&self) -> bool {
            false
        }

        #[unsafe(method(mouseDown:))]
        fn mouse_down(&self, _event: &NSEvent) {
            self.ivars().start.set(NSEvent::mouseLocation());
            self.report(Drag::Began);
        }

        #[unsafe(method(mouseDragged:))]
        fn mouse_dragged(&self, _event: &NSEvent) {
            let start = self.ivars().start.get();
            let now = NSEvent::mouseLocation();
            self.report(Drag::Moved(NSPoint::new(now.x - start.x, now.y - start.y)));
        }

        #[unsafe(method(mouseUp:))]
        fn mouse_up(&self, _event: &NSEvent) {
            self.report(Drag::Ended);
        }
    }

    unsafe impl NSObjectProtocol for DragView {}
);

impl DragView {
    pub fn new(mtm: MainThreadMarker) -> Retained<Self> {
        let this = Self::alloc(mtm).set_ivars(DragIvars::default());
        // SAFETY: this is the designated initialiser, called with its documented types.
        unsafe { msg_send![super(this), initWithFrame: NSRect::ZERO] }
    }

    pub fn on_drag(&self, callback: impl Fn(Drag) + 'static) {
        let _ = self.ivars().on_drag.set(Box::new(callback));
    }

    fn report(&self, drag: Drag) {
        if let Some(on_drag) = self.ivars().on_drag.get() {
            on_drag(drag);
        }
    }
}

pub struct GuideIvars {
    snapped: Cell<(bool, bool)>,
    theme: Cell<Theme>,
}

define_class!(
    /// Dotted lines through the screen centre, shown while dragging; solid accent when snapped.
    #[unsafe(super(NSView))]
    #[thread_kind = MainThreadOnly]
    #[ivars = GuideIvars]
    pub struct GuideView;

    impl GuideView {
        #[unsafe(method(drawRect:))]
        fn draw_rect(&self, _dirty: NSRect) {
            self.draw();
        }
    }

    unsafe impl NSObjectProtocol for GuideView {}
);

impl GuideView {
    pub fn new(mtm: MainThreadMarker) -> Retained<Self> {
        let this = Self::alloc(mtm).set_ivars(GuideIvars {
            snapped: Cell::default(),
            theme: Cell::new(FAMILIES[0].dark),
        });
        // SAFETY: this is the designated initialiser, called with its documented types.
        unsafe { msg_send![super(this), initWithFrame: NSRect::ZERO] }
    }

    pub fn set_theme(&self, theme: Theme) {
        self.ivars().theme.set(theme);
    }

    /// Marks which centre lines the panel sits on: the vertical one, then the horizontal one.
    pub fn set_snapped(&self, vertical: bool, horizontal: bool) {
        self.ivars().snapped.set((vertical, horizontal));
        self.setNeedsDisplay(true);
    }

    fn draw(&self) {
        let bounds = self.bounds();
        let (mid, max) = (bounds.mid(), bounds.max());
        let (vertical, horizontal) = self.ivars().snapped.get();
        let theme = self.ivars().theme.get();
        for (from, to, snapped) in [
            (
                NSPoint::new(mid.x, 0.0),
                NSPoint::new(mid.x, max.y),
                vertical,
            ),
            (
                NSPoint::new(0.0, mid.y),
                NSPoint::new(max.x, mid.y),
                horizontal,
            ),
        ] {
            let line = NSBezierPath::bezierPath();
            line.moveToPoint(from);
            line.lineToPoint(to);
            line.setLineWidth(2.5);
            line.setLineCapStyle(NSLineCapStyle::Round);
            // Zero-length dashes with round caps draw dots.
            let dots = [0.0, 9.0];
            // SAFETY: the count is the length of the pattern, which the path copies.
            unsafe { line.setLineDash_count_phase(dots.as_ptr(), 2, 0.0) };
            if snapped {
                theme.accent().setStroke();
            } else {
                theme.muted().colorWithAlphaComponent(0.6).setStroke();
            }
            line.stroke();
        }
    }
}
