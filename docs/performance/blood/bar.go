package main

import (
	"os"
	"path/filepath"
)

// Every query answers with an empty popup, and every change is accepted.
const sketchybarFake = `#!/bin/sh
[ "$1" = --query ] && echo '{"popup":{"items":[]}}'
exit 0
`

const pmsetFake = `#!/bin/sh
echo "Now drawing from 'Battery Power'"
echo " -InternalBattery-0 (id=1)	83%; discharging; 4:12 remaining present: true"
`

// barCases times the SketchyBar plugins of -ref against the commands that replaced them. The bar,
// the battery and the front app are stand-ins; helpers is a folder with the helpers of -ref, built.
func barCases(work, dotbin, oldDotbin, helpers string) []*benchCase {
	plugins := filepath.Join(work, "old/desktop/sketchybar/plugins")
	old := func(script string, args ...string) command {
		return command{"env", append([]string{"SENDER=front_app_switched", "INFO=Rex", "NAME=bench", "bash", filepath.Join(plugins, script)}, args...)}
	}
	new := func(args ...string) command {
		return command{"env", append([]string{"SENDER=front_app_switched", "INFO=Rex", "NAME=bench", dotbin, "bar"}, args...)}
	}
	pictures := []string{filepath.Join(plugins, "pixel.py"), filepath.Join(work, "px"), "0xffe6ebe6", "0xff6b776f", "0xffe0b64a", "0xffe0685f", "0xff7fb8d9", "0xff7ee787"}
	barFixture(work, oldDotbin, helpers)
	return []*benchCase{
		{Label: "CPU, memory and disk", Live: true, Before: old("meters.sh"), After: new("system")},
		{Label: "Front app", Live: true, Before: old("front_app.sh"), After: new("front-app")},
		{Label: "Workspace name", Live: true, Before: old("spaces.sh"), After: new("spaces")},
		{Label: "Battery popup", Live: true, Before: old("bat.sh"), After: new("bat")},
		{Label: "Click that opens a popup", Live: true, Before: old("popup_click.sh", "bat"), After: new("popup", "bat")},
		{Label: "All pixel pictures", Live: true, Before: command{"python3", pictures}, After: new("pictures")},
	}
}

func barFixture(work, oldDotbin, helpers string) {
	bin := filepath.Join(work, "bin")
	home := filepath.Join(work, "home")
	config := filepath.Join(work, "old/desktop/sketchybar")
	write(filepath.Join(bin, "sketchybar"), sketchybarFake, 0o755)
	write(filepath.Join(bin, "pmset"), pmsetFake, 0o755)
	write(filepath.Join(bin, "lsappinfo"), "#!/bin/sh\necho '\"LSDisplayName\"=\"Rex\"'\n", 0o755)
	write(filepath.Join(bin, "spaceman"), "#!/bin/sh\necho '{\"active_workspaces\":[\"T\"]}'\n", 0o755)
	write(filepath.Join(home, ".cache/sketchybar/theme"), "dark\n", 0o644)
	check(os.MkdirAll(filepath.Join(home, ".config"), 0o755))
	check(os.MkdirAll(filepath.Join(home, ".local/bin"), 0o755))
	check(os.Symlink(config, filepath.Join(home, ".config/sketchybar")))
	check(os.Symlink(oldDotbin, filepath.Join(home, ".local/bin/dotbin")))
	text("cp", "-R", helpers+"/.", filepath.Join(config, "helper"))
	check(os.Setenv("CONFIG_DIR", config))
}
