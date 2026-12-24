mod actions;
mod keys;
mod layout;
mod list;
mod render;
mod window;

use std::cell::{Cell, RefCell};
use std::collections::HashMap;
use std::ffi::c_void;
use std::ptr;

use objc2::rc::Retained;
use objc2::runtime::{AnyObject, Sel};
use objc2::{DefinedClass, MainThreadMarker, MainThreadOnly, define_class, msg_send, sel};
use objc2_app_kit::{
    NSApplication, NSApplicationDelegate, NSClickGestureRecognizer, NSControl,
    NSControlTextEditingDelegate, NSImage, NSRunningApplication, NSTableColumn, NSTableRowView,
    NSTableView, NSTableViewDataSource, NSTableViewDelegate, NSTextFieldDelegate, NSTextView,
    NSView, NSWindowDelegate, NSWorkspace, NSWorkspaceApplicationKey,
    NSWorkspaceDidActivateApplicationNotification,
};
use objc2_foundation::{
    NSInteger, NSKeyValueObservingOptions, NSNotification, NSObject,
    NSObjectNSKeyValueObserverRegistration, NSObjectNSThreadPerformAdditions, NSObjectProtocol,
    NSPoint, NSString, ns_string,
};

use crate::scan::{self, AppEntry};
use crate::settings;
use crate::themes::{FAMILIES, Family, Theme};
use crate::views::RowView;
use actions::ActionMenu;
use layout::Ui;
use list::Row;

#[derive(Clone, Copy, PartialEq)]
enum Mode {
    Apps,
    Themes,
}

pub struct State {
    ui: Ui,
    mode: Cell<Mode>,
    theme: Cell<Theme>,
    apps: RefCell<Vec<AppEntry>>,
    rows: RefCell<Vec<Row>>,
    /// Bundle paths, most recently activated first.
    mru: RefCell<Vec<String>>,
    icons: RefCell<HashMap<String, Retained<NSImage>>>,
    menu: RefCell<ActionMenu>,
    drag_origin: Cell<NSPoint>,
}

define_class!(
    #[unsafe(super(NSObject))]
    #[thread_kind = MainThreadOnly]
    #[ivars = State]
    pub struct Switcher;

    unsafe impl NSObjectProtocol for Switcher {}

    unsafe impl NSApplicationDelegate for Switcher {
        #[unsafe(method(applicationDidFinishLaunching:))]
        fn did_finish_launching(&self, _note: &NSNotification) {
            self.start();
        }

        // `open -a AppSwitcher` on a running instance lands here: that's the toggle.
        #[unsafe(method(applicationShouldHandleReopen:hasVisibleWindows:))]
        fn should_handle_reopen(&self, _app: &NSApplication, _visible: bool) -> bool {
            if self.ivars().ui.panel.isVisible() {
                self.hide();
            } else {
                self.show();
            }
            false
        }
    }

    unsafe impl NSWindowDelegate for Switcher {
        #[unsafe(method(windowDidResignKey:))]
        fn did_resign_key(&self, _note: &NSNotification) {
            self.hide();
        }
    }

    unsafe impl NSControlTextEditingDelegate for Switcher {
        #[unsafe(method(controlTextDidChange:))]
        fn text_did_change(&self, _note: &NSNotification) {
            self.close_actions();
            self.refilter();
        }

        #[unsafe(method(control:textView:doCommandBySelector:))]
        fn do_command(&self, _control: &NSControl, _editor: &NSTextView, command: Sel) -> bool {
            self.run_command(command)
        }
    }

    unsafe impl NSTextFieldDelegate for Switcher {}

    unsafe impl NSTableViewDataSource for Switcher {
        #[unsafe(method(numberOfRowsInTableView:))]
        fn number_of_rows(&self, _table: &NSTableView) -> NSInteger {
            self.ivars().rows.borrow().len() as NSInteger
        }
    }

    unsafe impl NSTableViewDelegate for Switcher {
        #[unsafe(method_id(tableView:rowViewForRow:))]
        fn row_view(&self, _table: &NSTableView, _row: NSInteger) -> Option<Retained<NSTableRowView>> {
            Some(RowView::new(self.mtm()).into_super())
        }

        #[unsafe(method(tableView:heightOfRow:))]
        fn row_height(&self, _table: &NSTableView, row: NSInteger) -> f64 {
            if self.is_header(row) { 40.0 } else { 50.0 }
        }

        #[unsafe(method(tableView:shouldSelectRow:))]
        fn should_select(&self, _table: &NSTableView, row: NSInteger) -> bool {
            !self.is_header(row)
        }

        #[unsafe(method_id(tableView:viewForTableColumn:row:))]
        fn cell_view(
            &self,
            table: &NSTableView,
            _column: Option<&NSTableColumn>,
            row: NSInteger,
        ) -> Option<Retained<NSView>> {
            self.view_for(table, row)
        }
    }

    impl Switcher {
        #[unsafe(method(clicked))]
        fn clicked(&self) {
            self.close_actions();
            if let Some(row) = self.row(self.ivars().ui.table.clickedRow()) {
                self.activate(&row);
            }
        }

        #[unsafe(method(actionClicked:))]
        fn action_clicked(&self, click: &NSClickGestureRecognizer) {
            self.click_action(click);
        }

        #[unsafe(method(appActivated:))]
        fn app_activated(&self, note: &NSNotification) {
            self.promote(note);
        }

        #[unsafe(method(refreshTheme))]
        fn refresh_theme(&self) {
            self.follow_system();
        }

        #[unsafe(method(trashed:))]
        fn trashed(&self, path: &NSString) {
            self.forget(&path.to_string());
        }

        #[unsafe(method(observeValueForKeyPath:ofObject:change:context:))]
        fn observe_value(
            &self,
            _key: Option<&NSString>,
            _object: Option<&AnyObject>,
            _change: Option<&AnyObject>,
            _context: *mut c_void,
        ) {
            // Wait until the application has finished switching.
            // SAFETY: `refreshTheme` is defined above and takes no argument.
            unsafe {
                self.performSelectorOnMainThread_withObject_waitUntilDone(sel!(refreshTheme), None, false);
            }
        }
    }
);

impl Switcher {
    pub fn new(mtm: MainThreadMarker) -> Retained<Self> {
        let this = Self::alloc(mtm).set_ivars(State {
            ui: Ui::new(mtm),
            mode: Cell::new(Mode::Apps),
            theme: Cell::new(FAMILIES[0].dark),
            apps: RefCell::default(),
            rows: RefCell::default(),
            mru: RefCell::default(),
            icons: RefCell::default(),
            menu: RefCell::default(),
            drag_origin: Cell::default(),
        });
        // SAFETY: `init` is the designated initialiser of NSObject.
        unsafe { msg_send![super(this), init] }
    }

    fn app(&self) -> Retained<NSApplication> {
        NSApplication::sharedApplication(self.mtm())
    }

    fn saved_theme(&self) -> Theme {
        settings::appearance().pick(Family::named(&settings::family()), &self.app())
    }

    fn start(&self) {
        self.build_ui();
        // SAFETY: the switcher observes for the life of the process and overrides `observeValueForKeyPath:`.
        unsafe {
            self.app().addObserver_forKeyPath_options_context(
                self,
                ns_string!("effectiveAppearance"),
                NSKeyValueObservingOptions::empty(),
                ptr::null_mut(),
            );
        }

        let mut mru = self.ivars().mru.borrow_mut();
        for path in scan::front_path().into_iter().chain(scan::running_paths()) {
            if !mru.contains(&path) {
                mru.push(path);
            }
        }
        drop(mru);
        // SAFETY: `appActivated:` is defined above and takes a notification.
        unsafe {
            NSWorkspace::sharedWorkspace()
                .notificationCenter()
                .addObserver_selector_name_object(
                    self,
                    sel!(appActivated:),
                    Some(NSWorkspaceDidActivateApplicationNotification),
                    None,
                );
        }
        self.monitor_keys();
        self.show();
    }

    fn set_mode(&self, mode: Mode) {
        self.close_actions();
        self.ivars().mode.set(mode);
        self.ivars().ui.search.setStringValue(ns_string!(""));
        self.apply_theme(self.saved_theme());
        self.refilter();
    }

    /// Moves the app that just came to the front to the head of the recent list.
    fn promote(&self, note: &NSNotification) {
        // SAFETY: a constant string exported by AppKit.
        let key = unsafe { NSWorkspaceApplicationKey };
        let path = note
            .userInfo()
            .and_then(|info| info.objectForKey(key))
            .and_then(|app| app.downcast::<NSRunningApplication>().ok())
            .and_then(|app| scan::bundle_path(&app));
        let Some(path) = path.filter(|path| scan::own_path().as_ref() != Some(path)) else {
            return;
        };
        let mut mru = self.ivars().mru.borrow_mut();
        mru.retain(|other| *other != path);
        mru.insert(0, path);
    }
}
