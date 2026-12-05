package main

import (
	"fmt"
)

const stationTemplate = `global:{{.Global.Key}}
{{ range .Enabled }}{{ . }}:enable
{{ end }}`

func ToKey(network, station string) string {
	return fmt.Sprintf("%s_%s", network, station)
}

func ToStream(network, station, location string) string {
	return fmt.Sprintf("%s_%s_%s", network, station, location)
}

type Station struct {
	Global  Global
	Network string
	Code    string
	Enabled []string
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
