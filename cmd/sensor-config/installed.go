package main

import (
	"log"

	"regexp"
	"sort"
	"strings"

	"github.com/GeoNet/delta/meta"
)

func (s Settings) InstalledSensors(set *meta.Set, name string, match *regexp.Regexp, networks string, list ...string) (Group, bool) {

	nets := make(map[string]interface{})
	for _, n := range strings.Split(networks, ",") {
		if n = strings.TrimSpace(n); n != "" {
			nets[n] = true
		}
	}

	types := make(map[string]interface{})
	for _, t := range list {
		types[strings.TrimSpace(t)] = true
	}

	var stations []Station
	for _, stn := range set.Stations() {
		net, ok := set.Network(stn.Network)
		if !ok {
			continue
		}
		if _, ok := nets[net.Code]; !ok {
			continue
		}

		var sites []Site
		for _, site := range set.Sites() {
			if site.Station != stn.Code {
				continue
			}

			if !match.MatchString(site.Location) {
				continue
			}

			sensors := make(map[Sensor][]string)

			for _, collection := range set.Collections(site) {

				if _, ok := types[collection.Component.Type]; !ok && len(types) > 0 {
					continue
				}

				info, err := Response(s.resp, collection)
				if err != nil {
					continue
				}
				log.Println(info)

				sensor := Sensor{
					Make:   collection.InstalledSensor.Make,
					Model:  collection.InstalledSensor.Model,
					Serial: collection.InstalledSensor.Serial,
					Type:   collection.Component.Type,

					Azimuth: collection.InstalledSensor.Azimuth,
					Method:  collection.Method,
					Dip:     collection.InstalledSensor.Dip,

					Vertical: collection.Vertical,
					North:    collection.North,
					East:     collection.East,

					Sensitivity: info.Sensitivity,
					Gain:        info.Gain,
					Bias:        info.Bias,
					Input:       info.Input,
					Output:      info.Output,

					StartDate: collection.Start,
					EndDate:   collection.End,
				}

				sensors[sensor] = append(sensors[sensor], collection.Code())
			}

			var list []Sensor
			for sensor, chans := range sensors {
				dedupe := make(map[string]interface{})
				for _, c := range chans {
					dedupe[c] = true
				}
				var channels []string
				for k := range dedupe {
					channels = append(channels, k)
				}
				sort.Strings(channels)
				sensor.Channels = strings.Join(channels, ",")
				list = append(list, sensor)
			}

			// need at least one sensor
			if list == nil {
				continue
			}

			sort.Slice(list, func(i, j int) bool {
				return list[i].Less(list[j])
			})

			sites = append(sites, Site{
				Code: site.Location,

				Latitude:  site.Latitude,
				Longitude: site.Longitude,
				Elevation: site.Elevation,
				Depth:     site.Depth,
				Datum:     site.Datum,
				Survey:    site.Survey,

				StartDate: site.Start,
				EndDate:   site.End,

				Sensors: list,
			})
		}

		// need at least one site
		if sites == nil {
			continue
		}

		sort.Slice(sites, func(i, j int) bool {
			return sites[i].Less(sites[j])
		})

		stations = append(stations, Station{
			Code:        stn.Code,
			Name:        stn.Name,
			Network:     stn.Network,
			External:    net.External,
			Description: net.Description,

			Latitude:  stn.Latitude,
			Longitude: stn.Longitude,
			Elevation: stn.Elevation,
			Depth:     stn.Depth,
			Datum:     stn.Datum,

			StartDate: stn.Start,
			EndDate:   stn.End,

			Sites: sites,
		})
	}

	return Group{Name: name, Stations: stations}, true
}
