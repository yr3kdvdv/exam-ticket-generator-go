package main

import (
	_ "embed"
	"encoding/base64"
	"fmt"
	"strings"
)

var (
	//go:embed ui/index.html
	page string
	//go:embed ui/aurora.css
	styles string
	//go:embed ui/aurora.js
	script string
	//go:embed ui/fonts/Manrope.woff2
	manrope []byte
	//go:embed ui/fonts/Unbounded.woff2
	unbounded []byte
)

func pageHTML(bridge string) string {
	fonts := fmt.Sprintf(`
@font-face { font-family: Manrope; src: url(data:font/woff2;base64,%s) format("woff2"); font-weight: 200 800; font-display: swap; }
@font-face { font-family: Unbounded; src: url(data:font/woff2;base64,%s) format("woff2"); font-weight: 200 900; font-display: swap; }
`, base64.StdEncoding.EncodeToString(manrope), base64.StdEncoding.EncodeToString(unbounded))
	return strings.NewReplacer(
		"/* FONTS */", fonts,
		"/* AURORA_CSS */", styles,
		"/* AURORA_JS */", bridge+"\n"+script,
	).Replace(page)
}
