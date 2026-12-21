package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

const globalTemplate = `{{ if .Header }}###
### Delivered by puppet
###
{{ end }}# Defines the channel code of the preferred stream used eg by scautopick and
# scrttv. If no component code is given, 'Z' will be used by default.
detecStream = {{.Stream}}

# Defines the location code of the preferred stream used eg by scautopick and
# scrttv.
detecLocid = {{.Location}}{{ if not .Amplitudes }}

# Defines if amplitude calculation is enabled. If disabled then this station
# will be skipped for amplitudes and magnitudes.
amplitudes.enable = {{.Amplitudes}}{{ end }}
`

type Global struct {
	Header   bool
	Stream   string
	Location string
}

func (p Global) IsValid() bool {
	return p.Style() != ""
}

func (p Global) Id() string {
	return "global"
}

func (p Global) Template() string {
	return globalTemplate
}

func (p Global) Amplitudes() bool {
	switch p.Style() {
	case "broadband", "weak":
		return true
	default:
		return false
	}
}

func (p Global) Style() string {
	switch {
	case strings.HasPrefix(p.Stream, "HH"):
		return "broadband"
	case strings.HasPrefix(p.Stream, "EH"):
		return "weak"
	case strings.HasPrefix(p.Stream, "SH"):
		return "weak"
	case strings.HasPrefix(p.Stream, "HN"):
		return "strong"
	case strings.HasPrefix(p.Stream, "BN"):
		return "strong"
	case strings.HasPrefix(p.Stream, "LF"):
		return "geomag"
	case strings.HasPrefix(p.Stream, "BT"):
		return "tsunami"
	case strings.HasPrefix(p.Stream, "HD"):
		return "acoustic"
	case strings.HasPrefix(p.Stream, "LD"):
		return "acoustic"
	default:
		return ""
	}
}

func (p Global) Rate() string {
	switch {
	case strings.HasPrefix(p.Stream, "BT"):
		return ""
	case strings.HasPrefix(p.Stream, "B"):
		return "lowrate"
	case strings.HasPrefix(p.Stream, "S"):
		return "lowrate"
	default:
		return ""
	}
}

func (p Global) Key() string {
	switch r := p.Rate(); r {
	case "":
		return fmt.Sprintf("%s_%s", p.Style(), p.Location)
	default:
		return fmt.Sprintf("%s_%s_%s", p.Style(), r, p.Location)
	}
}

func (p Global) Path() string {
	return filepath.Join(p.Id(), fmt.Sprintf("profile_%s", p.Key()))
}
