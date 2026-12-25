package dotbin

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestAFailedRowMakesRoomForItsStatus(t *testing.T) {
	const name = "Conference Room Speaker"
	m := newMachine(t)
	m.answers("sketchybar --query", `{"label":{"value":"`+name+`"}}`)
	// The temporary home has no barkit, so the switch fails.
	m.dotbin("bar", "output", "set", "67", "3")
	calls := strings.Split(strings.TrimSpace(m.calls()), "\n")
	contains(t, m.calls(), "label=Conference Room S…\n")
	contains(t, calls[len(calls)-1], "--set vol.ul.p.3 background.image.drawing=off label="+name)
}

func TestAPopupIsRebuiltOnlyWhenItsRowsAreMissing(t *testing.T) {
	const rows = "_\tSong\twhite\t"
	for _, c := range []struct {
		name    string
		items   []string
		rebuilt bool
	}{
		{"after a reload", []string{}, true},
		{"unchanged", []string{"media.p.a", "media.p.t", "media.p.g", "media.p.0", "media.p.z"}, false},
		{"with an item of the caller", []string{"media.p.a", "media.p.t", "media.p.g", "media.slider", "media.p.0", "media.p.z"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := newMachine(t)
			m.write(".cache/sketchybar/popup.media", "MEDIA\n"+rows)
			reply, err := json.Marshal(map[string]any{"popup": map[string]any{"items": c.items}})
			check(t, err)
			m.answers("sketchybar --query", string(reply))
			_, status := m.runWith(rows, dotbin, "bar", "rows", "media", "MEDIA")
			equal(t, status, 0)
			if c.rebuilt {
				contains(t, m.calls(), "--add", "media.p.0")
			} else {
				lacks(t, m.calls(), "--add", "--set")
			}
		})
	}
}

func TestTheDockerPanelStartsAndAsks(t *testing.T) {
	m := newMachine(t)
	m.answers("sketchybar --query", `{"popup":{"items":[]},"bounding_rects":{"display-1":{"origin":[0,0],"size":[380,28]}}}`)
	m.answers("docker ps", "aaa111aaa111\tshop-web-1\texited\tExited (0) 2 days ago\tweb\tshop\tweb\nbbb222bbb222\ttool\trunning\tUp 3 hours\ttool\t\t\n")
	m.answers("docker container", "aaa111aaa111\tfalse\t3000 \nbbb222bbb222\ttrue\t\n")
	m.dotbin("bar", "docker")
	contains(t, m.calls(), "docker start aaa111aaa111", "docker up shop", "docker ask stop bbb222bbb222", "--set docker drawing=on label.drawing=on label=1")
	lacks(t, m.calls(), "'docker stop bbb222bbb222'")
}

func TestTheWhaleStaysWhenDockerIsOff(t *testing.T) {
	m := newMachine(t)
	m.failing = "docker ps"
	m.answers("sketchybar --query", `{"popup":{"items":[]}}`)
	m.dotbin("bar", "docker")
	contains(t, m.calls(), "docker orbstack", "--set docker drawing=on label.drawing=off")
}

func TestTheTailscaleSwitchRunsUp(t *testing.T) {
	m := newMachine(t)
	m.answers("tailscale status", `{"BackendState":"Stopped"}`)
	m.answers("sketchybar --query", `{"popup":{"items":[]},"label":{"value":"off"}}`)
	m.dotbin("bar", "switch-ts", "up")
	contains(t, m.calls(), "tailscale up\n", "bar switch-ts up")
	m.forget()
	m.dotbin("bar", "switch-ts", "logout")
	lacks(t, m.calls(), "tailscale")
}

func TestAnAgentIsAnsweredOnlyOnTheScreenThePanelShowed(t *testing.T) {
	const address = "rex:session:01a:block:02b"
	m := newMachine(t, "REX_BIN=rex")
	m.answers("sketchybar --query", `{"popup":{"items":[]}}`)
	state := func(name string) {
		m.answers("rex --autostart=false", `[{"app":"claude-code","state":"`+name+`","cwd":"/x/shop","session_id":"session:01a","block_id":"block:02b"}]`)
	}
	state("blocked")
	// The stand-in answers every rex call alike, so the screen is the same text as the list.
	m.dotbin("bar", "press", "pilo", "answer", address)
	contains(t, m.calls(), "capture -s session:01a -b block:02b", "pilo return "+address, "pilo escape "+address)
	m.forget()
	m.dotbin("bar", "press", "pilo", "return", address)
	contains(t, m.calls(), "send-key -s session:01a -b block:02b enter")
	m.forget()
	m.dotbin("bar", "press", "pilo", "answer", address)
	state("working")
	m.dotbin("bar", "press", "pilo", "escape", address)
	lacks(t, m.calls(), "send-key")
}

func TestALogoChoiceIsWrittenToTheConfig(t *testing.T) {
	m := newMachine(t)
	m.write(".config/sketchybar/config.sh", "LOGO=pi   # the logo\n")
	m.dotbin("bar", "press", "logo", "logo", "mask")
	m.dotbin("bar", "press", "logo", "logo", "x;y")
	text, err := os.ReadFile(m.home + "/.config/sketchybar/config.sh")
	check(t, err)
	equal(t, string(text), "LOGO=mask # the logo\n")
	contains(t, m.calls(), "sketchybar --reload")
}

func TestAWindowMovesOnlyToAWorkspace(t *testing.T) {
	m := newMachine(t)
	m.dotbin("bar", "press", "spaces", "move", "W")
	m.dotbin("bar", "press", "spaces", "move", "--x")
	contains(t, m.calls(), "spaceman ctl move W\n")
	lacks(t, m.calls(), "--x")
}

func TestAFocusSessionPausesAndCounts(t *testing.T) {
	m := newMachine(t)
	m.answers("sketchybar --query", `{"popup":{"items":["clock.p.0"]}}`)
	state := func() string {
		text, _ := os.ReadFile(m.home + "/.cache/sketchybar/focus")
		return string(text)
	}
	m.dotbin("bar", "press", "focus", "start", "7")
	equal(t, state(), "")
	m.dotbin("bar", "press", "focus", "start", "25")
	contains(t, state(), "\t25\n")
	contains(t, m.calls(), "icon=25m", "focus pause", "focus end")
	m.dotbin("bar", "press", "focus", "pause")
	contains(t, state(), "0\t25\t")
	m.write(".cache/sketchybar/focus", "0\t25\t600\n")
	m.dotbin("bar", "press", "focus", "end")
	equal(t, state(), "")
	log, err := os.ReadFile(m.home + "/.cache/sketchybar/focus.log")
	check(t, err)
	contains(t, string(log), "\t15\n")
}

func TestTheIconsKeepMovingAfterARefusedPicture(t *testing.T) {
	m := newMachine(t)
	m.failing = "bad.png"
	m.write(".cache/sketchybar/reels/cpu", "0\t\n200\tbad.png\n200\tgood.png\n")
	ended := make(chan int)
	go func() {
		_, status := m.run(dotbin, "bar", "reels")
		ended <- status
	}()
	m.eventually("bad.png")
	m.forget()
	m.eventually("good.png")
	m.write(".cache/sketchybar/reels.pid", "0\n")
	equal(t, <-ended, 0)
}

func TestAStuckPlayerDoesNotHideTheOneThatPlays(t *testing.T) {
	m := newMachine(t, "NAME=media", "SENDER=media_update")
	m.write(".cache/sketchybar/appname.org.example.Browser", "browser\n")
	m.answers("sketchybar --query", `{"popup":{"items":[]}}`)
	m.answers("media-control get", `{"title":"AutoPlay","playing":true,"bundleIdentifier":"com.apple.Music","contentItemIdentifier":"PLACEHOLDER=431::432"}`)
	m.answers("media-control get --bundle-id=org.example.Browser", `[{"title":"A video","playing":true,"bundleIdentifier":"org.example.Browser"}]`)
	m.dotbin("bar", "media")
	contains(t, m.calls(), "label=A video")
	lacks(t, m.calls(), "AutoPlay")
}

func TestAPictureThatComesLateIsStillShown(t *testing.T) {
	m := newMachine(t, "NAME=media", "SENDER=routine")
	track := `{"title":"A video","playing":true,"bundleIdentifier":"org.example.Browser"`
	m.answers("sketchybar --query", `{"popup":{"items":[]}}`)
	m.answers("media-control get", track+"}")
	m.dotbin("bar", "media")
	contains(t, m.calls(), "label=ALBUM ART")
	m.forget()
	m.answers("media-control get", track+`,"artworkData":"/9j/4AAQ"}`)
	m.dotbin("bar", "media")
	contains(t, m.calls(), "background.image="+m.home+"/.cache/sketchybar/art-")
}

func TestAnAppSwitchGlidesWithoutTouchingTheName(t *testing.T) {
	m := newMachine(t, "NAME=front_app", "SENDER=front_app_switched")
	m.answers("lsappinfo front", "ASN:0x0-0x1:\n")
	m.answers("lsappinfo info", "\"LSDisplayName\"=\"Rex\"\n")
	switchFrom := func(name string) string {
		m.write(".cache/sketchybar/front_app.last", name+"\n")
		m.write(".cache/sketchybar/media_state", "none\n")
		m.forget()
		m.dotbin("bar", "front-app")
		lacks(t, m.calls(), "front_app label.width", "front_app padding_right", "front_app.gap width")
		contains(t, m.calls(), "--set front_app label=rex", "--set front_app.gap padding_right=")
		return m.calls()
	}
	switchFrom("aside")
	// The first switch knew no width of the title yet; from here on it stays the same.
	shrinks := switchFrom("raycast agents")
	contains(t, shrinks, "--animate")
	equal(t, strings.Index(shrinks, "label=rex") < strings.Index(shrinks, "--animate"), true)
	grows := switchFrom("x")
	equal(t, strings.Index(grows, "label=rex") > strings.Index(grows, "--animate"), true)
}
