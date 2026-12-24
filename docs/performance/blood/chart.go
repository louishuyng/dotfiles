package main

import (
	"cmp"
	"fmt"
	"html"
	"slices"
	"strings"
)

const (
	labelX   = 24
	barX     = 330
	fullBar  = 380 // width of "as long as before"
	valueX   = 900
	rowStep  = 34
	chartTop = 112
	noise    = 0.03 // smaller differences than this count as equal
	style    = `text{font:14px ui-monospace,SFMono-Regular,Menlo,monospace;fill:#1f2328}
.title{font-size:18px;font-weight:600}.muted{fill:#59636e;font-size:12px}
.before{fill:#d1d9e0}.page{fill:#fff}.after{fill:#a40e26}.same{fill:#818b98}.slower{fill:#9a6700}.mark{stroke:#59636e;stroke-dasharray:3 3}
@media (prefers-color-scheme:dark){text{fill:#f0f6fc}.muted{fill:#9198a1}.before{fill:#3d444d}.page{fill:#0d1117}.after{fill:#f85149}.same{fill:#656c76}.slower{fill:#d29922}.mark{stroke:#9198a1}}`
)

// draw shows each command as a share of the one it replaced: absolute times span 100x, so
// a millisecond axis would hide every small bar.
func draw(r report) string {
	var body strings.Builder
	y := chartTop
	section := func(title string, kept bool) {
		fmt.Fprintf(&body, `<text class="muted" x="%d" y="%d">%s</text>`+"\n", labelX, y, title)
		y += 24
		for _, c := range r.Cases {
			if c.Kept != kept {
				continue
			}
			row(&body, c, y)
			y += rowStep
		}
		y += 16
	}
	section("NOW IN USE", false)
	if slices.ContainsFunc(r.Cases, func(c *benchCase) bool { return c.Kept }) {
		section("OLD TOOL KEPT", true)
	}
	title := cmp.Or(r.Title, "Run time, before and after Blood")

	var out strings.Builder
	fmt.Fprintf(&out, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 920 %d" role="img" aria-label="%s, per command">`+"\n<style>%s</style>\n", y+16, html.EscapeString(title), style)
	fmt.Fprintf(&out, `<rect class="page" width="920" height="%d" rx="6"/>`+"\n", y+16)
	fmt.Fprintf(&out, `<text class="title" x="%d" y="36">%s</text>`+"\n", labelX, html.EscapeString(title))
	fmt.Fprintf(&out, `<text class="muted" x="%d" y="58">Bar: share of the old time, shorter is faster; grey is within 3%%. Right: median ms of %d runs.</text>`+"\n", labelX, r.Rounds)
	fmt.Fprintf(&out, `<text class="muted" x="%d" y="76">%s, %s</text>`+"\n", labelX, html.EscapeString(r.Machine), r.Date)
	fmt.Fprintf(&out, `<line class="mark" x1="%d" x2="%d" y1="%d" y2="%d"/>`+"\n", barX+fullBar, barX+fullBar, chartTop-8, y-24)
	fmt.Fprintf(&out, `<text class="muted" x="%d" y="%d" text-anchor="middle">old time</text>`+"\n", barX+fullBar, chartTop-14)
	out.WriteString(body.String())
	out.WriteString("</svg>\n")
	return out.String()
}

func row(body *strings.Builder, c *benchCase, y int) {
	before, after := median(c.Old), median(c.New)
	class := "same"
	if after < before*(1-noise) {
		class = "after"
	} else if after > before*(1+noise) {
		class = "slower"
	}
	fmt.Fprintf(body, `<text x="%d" y="%d">%s</text>`, labelX, y+13, html.EscapeString(c.Label))
	fmt.Fprintf(body, `<rect class="before" x="%d" y="%d" width="%d" height="18" rx="2"/>`, barX, y, fullBar)
	fmt.Fprintf(body, `<rect class="%s" x="%d" y="%d" width="%.1f" height="10" rx="2"/>`, class, barX, y+4, fullBar*min(1, after/before))
	fmt.Fprintf(body, `<text x="%d" y="%d" text-anchor="end">%.1f → %.1f</text>`+"\n", valueX, y+13, before, after)
}
