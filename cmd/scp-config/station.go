package main

import (
	"fmt"
)

const stationTemplate = `{{ if .Header}}###
### Delivered by puppet
###
{{ end }}{{ if .Global }}{{ if .Global.IsValid }}global:{{.Global.Key}}
{{ end }}{{ end }}{{ range $k, $v := .Keys }}{{ $k }}:{{ $v }}
{{ end }}`

func ToKey(network, station string) string {
	return fmt.Sprintf("%s_%s", network, station)
}

func ToStream(network, station, location string) string {
	return fmt.Sprintf("%s_%s_%s", network, station, location)
}

type Station struct {
	Header   bool
	Global   *Global
	AutoPick *AutoPick
	Network  string
	Code     string
	Keys     map[string]string
}

func (s Station) Id() string {
	return "station"
}

func (s Station) Template() string {
	return stationTemplate
}

func (s Station) Key() string {
	return ToKey(s.Network, s.Code)
}

func (s Station) Path() string {
	return fmt.Sprintf("station_%s", s.Key())
}
