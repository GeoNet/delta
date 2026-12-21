package main

import (
	"fmt"
	"path/filepath"
)

const DefaultFilter = "RMHP(10)>>BW(4,2,15)>>STALTA(0.5,20)"
const DefaultCorrection = -0.05

const autopickTemplate = `{{ if .Header }}###
### Delivered by puppet
###
{{ end }}# Defines the filter to be used for picking.
detecFilter = "{{.Filter}}"

# The time correction applied to a detected pick.
timeCorr = {{.Correction}}

# Defines whether or not the streams are picked or not
detecEnable = {{.Enable}}
`

type AutoPick struct {
	Header       bool
	Style        string
	Filter       string
	Correction   float64
	Location     string
	SamplingRate float64
}

func (s AutoPick) IsValid() bool {
	switch s.Style {
	case "tsunami", "geomag":
		return false
	default:
		return true
	}
}

func (s AutoPick) Enable() bool {
	switch s.Style {
	case "broadband", "weak":
		return true
	default:
		return false
	}
}

func (s AutoPick) Id() string {
	return "scautopick"
}
func (s AutoPick) Key() string {
	return s.Style
}
func (s AutoPick) Template() string {
	return autopickTemplate
}

func (s AutoPick) Path() string {
	return filepath.Join(s.Id(), fmt.Sprintf("profile_%s", s.Key()))
}
