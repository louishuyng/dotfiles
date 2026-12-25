# desktop

The macOS desktop: windows, menu bar, keyboard. Placement rules and link targets
are in the [architecture guide](../docs/architecture.md#folder-map).

| Folder | Holds | Bootstrap task |
| --- | --- | --- |
| `spaceman/` | Tiling window manager. Validate with `spaceman config-check` | `desktop` |
| `sketchybar/` | Menu bar: settings and the launcher of the bar written in Blood. See [sketchybar/README.md](sketchybar/README.md) | `desktop` |
| `karabiner/` | Key remapping | `karabiner` |
| `muoi/` | Muỗi, a keyboard app switcher in Blood (pkg/ui) with an activity monitor and force quit, each switched on or off in `⌘,`; a new feature starts in `features.blood`; build with `bash bootstrap/bootstrap.sh muoi` | none: built by hand |
| `wallpapers/` | Wallpaper images | none |

Reload the bar after a change: `sketchybar --reload`.
