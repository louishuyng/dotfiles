# Pi interface

Run **`pi`** for the native terminal interface with [`pi-open-tui`](https://pi.dev/packages/pi-open-tui): a framed editor, a Git/runtime/context footer, and turn telemetry. Pi 1.5 or later is required. Pi uses its default color theme. The startup header comes from `agent/extensions/louis-header.ts`, which mirrors the Fish `louis_greet` page: a `PI` banner, then repo state and loaded context files, skills, extensions, and commands. It replaces both the `pi-open-tui` header (`"header": false` in `agent/open-tui.json`) and Pi's resource listing (`quietStartup: true`).

Run `/open-tui` to change its settings; they are stored in `agent/open-tui.json`. The Powerline package remains installed with its extensions disabled to avoid competing footers. The package declarations in `agent/settings.json` and [`native-pi-packages.json`](../config/native-pi-packages.json) include `pi-open-tui`. Install it on a new machine with:

```sh
pi install npm:pi-open-tui
```

The Fish `pi="pitago"` alias is removed. Existing shells must run `functions -e pi` once, or start a new Fish shell. Pitago's binary and private config were moved to `~/.local/state/pi-ui-backups/20261026-145821/`; credentials and sessions were not deleted. Its repository configuration is retained as historical reference, not an active frontend. See [ADR 0009](../../docs/adr/0009-pi-droid-styling.md).

## Checks

With Node.js and Pi installed on `PATH`, run from the repository root:

```sh
node --test tests/pi/shared-hooks.test.mjs
```

The test loads the shared-hook adapters without calling a model. Check the actual interface in Pi after `/reload`: resize the terminal, type a multiline draft, and confirm settings navigation remains usable.
