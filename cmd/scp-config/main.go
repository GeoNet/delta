package main

import (
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/GeoNet/delta"
	"github.com/GeoNet/delta/meta"
)

type Settings struct {
	debug      bool   // run application in debug mode
	base       string // optional delta base directory
	output     string // output caps key directory
	enabled    string // enabled application
	configured string // configured networks
	exclude    string // list of stations to exclude
	include    string // list of stations to include
	skip       string // list of streams to skip
	header     bool   // add file header
}

var (
	Version = "scp-config"
	Release = "dev"
)

func main() {

	var settings Settings

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "\n")
		fmt.Fprintf(os.Stderr, "Build a set of scp key files\n")
		fmt.Fprintf(os.Stderr, "\n")
		fmt.Fprintf(os.Stderr, "Version: %s (%s)\n", Version, Release)
		fmt.Fprintf(os.Stderr, "\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "\n")
		fmt.Fprintf(os.Stderr, "  %s [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		fmt.Fprintf(os.Stderr, "\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\n")
	}

	flag.BoolVar(&settings.debug, "debug", false, "run the application in debug mode")
	flag.StringVar(&settings.base, "base", "", "optional delta base directory")

	flag.StringVar(&settings.output, "output", "key", "output configuration directory")
	flag.StringVar(&settings.enabled, "enabled", "gaps", "provide the enabled applications")

	flag.StringVar(&settings.configured, "networks", "AK,CB,CH,EC,FI,HB,KI,NM,NZ,OT,RA,RT,SC,SI,SM,SP,TP,TR,WL,LG,TG", "comma separated list of networks to use")
	flag.StringVar(&settings.exclude, "exclude", "", "comma separated list of stations to skip (either NN_SSSS, or simply SSSS)")
	flag.StringVar(&settings.include, "include", "", "comma separated list of external stations to add (requires NN_SSSS)")
	flag.StringVar(&settings.skip, "skip", "", "comma separated list of streams to skip (requires NN_SSSS_LL)")
	flag.BoolVar(&settings.header, "header", false, "add a header to the key files")

	flag.Parse()

	if settings.debug {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}

	slog.Info(Version, "release", Release)

	var enabled []string
	for _, app := range strings.Split(settings.enabled, ",") {
		if app = strings.TrimSpace(app); app == "" {
			continue
		}
		enabled = append(enabled, app)
	}

	set, err := delta.NewBase(settings.base)
	if err != nil {
		log.Fatalf("unable to load delta set: %v", err)
	}

	if err := os.MkdirAll(settings.output, 0700); err != nil {
		log.Fatalf("unable to create output directory %s: %v", settings.output, err)
	}

	now := time.Now().UTC()

	files := make(map[string]string)

	if err := filepath.Walk(settings.output, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		switch d := filepath.Base(filepath.Dir(path)); d {
		case "global", "scautopick":
			files[filepath.Join(d, filepath.Base(path))] = path
		default:
			files[filepath.Base(path)] = path
		}
		return nil
	}); err != nil {
		log.Fatalf("unable to walk directory %q: %v", settings.output, err)
	}

	check := make(map[string]interface{})
	for _, n := range strings.Split(settings.configured, ",") {
		check[strings.TrimSpace(strings.ToUpper(n))] = true
	}

	extra := make(map[string]interface{})
	for _, v := range strings.Split(settings.include, ",") {
		extra[strings.TrimSpace(strings.ToUpper(v))] = true
	}

	skip := make(map[string]interface{})
	for _, v := range strings.Split(settings.skip, ",") {
		skip[strings.TrimSpace(strings.ToUpper(v))] = true
	}

	var unmatch []string
	for _, p := range strings.Split(settings.exclude, ",") {
		if s := func() string {
			switch r := strings.Split(strings.ToUpper(p), "_"); len(r) {
			case 2:
				return strings.TrimSpace(r[0]) + "_" + strings.TrimSpace(r[1])
			case 1:
				if strings.ContainsAny(r[0], "*?\\[") {
					return strings.TrimSpace(r[0])
				}
				return "*_" + strings.TrimSpace(r[0])
			default:
				return ""
			}
		}(); s != "" {
			unmatch = append(unmatch, s)
		}
	}

	globals := make(map[string]*Global)
	autoPicks := make(map[string]*AutoPick)
	stationMap := make(map[string]Station)

	lookup := make(map[string]meta.Network)
	for _, n := range set.Networks() {
		lookup[n.Code] = n
	}

	for _, station := range set.Stations() {
		if _, ok := check[station.Network]; !ok {
			if _, ok := extra[station.Code]; !ok {
				continue
			}
		}

		network, ok := lookup[station.Network]
		if !ok {
			continue
		}

		for _, site := range set.Sites() {
			if site.Station != station.Code {
				continue
			}

			stream := ToStream(network.External, station.Code, site.Location)
			if _, ok := skip[stream]; ok {
				continue
			}

			for _, collection := range set.Collections(site) {
				if collection.Start.After(now) || collection.End.Before(now) {
					continue
				}

				if v, ok := stationMap[ToKey(network.External, station.Code)]; ok {
					if v.Global != nil && collection.InstalledSensor.Location >= v.Global.Location {
						continue
					}
				}

				var code [2]byte
				copy(code[:], collection.Code())

				var global *Global

				for _, key := range enabled {
					switch key {
					case "autopick", "gaps":
						global = &Global{
							Header:   settings.header,
							Stream:   string(code[:]),
							Location: collection.Stream.Location,
						}
					}
				}

				var autoPick *AutoPick

				keys := make(map[string]string)
				for _, key := range enabled {
					switch key {
					case "caps":
						keys["capslink"] = "sl4caps"
					case "autopick":
						switch global.Style() {
						case "broadband", "weak", "strong":

							autoPick = &AutoPick{
								Header:       settings.header,
								Style:        global.Style(),
								Filter:       DefaultFilter,
								Correction:   DefaultCorrection,
								Location:     collection.Stream.Location,
								SamplingRate: collection.Stream.SamplingRate,
							}

							if _, ok := autoPicks[autoPick.Key()]; !ok {
								autoPicks[autoPick.Key()] = autoPick
							}

							if a, ok := autoPicks[autoPick.Key()]; ok {
								switch {
								case collection.Stream.Location < a.Location:
									autoPicks[autoPick.Key()] = autoPick
								case collection.Stream.SamplingRate > a.SamplingRate:
									autoPicks[autoPick.Key()] = autoPick
								}
							}

							keys["scautopick"] = global.Style()
						}
					default:
						keys[key] = "enable"
					}
				}

				// skip empty configuration
				if len(keys) == 0 {
					continue
				}

				if global != nil {
					if _, ok := globals[global.Key()]; !ok {
						globals[global.Key()] = global
					}
				}

				station := Station{
					Header:   settings.header,
					Global:   global,
					Code:     station.Code,
					Network:  network.External,
					AutoPick: autoPick,
					Keys:     keys,
				}

				stationMap[station.Key()] = station
			}
		}
	}

	var count int
	for _, g := range globals {
		slog.Debug("scp", slog.String("store", g.Path()))
		if err := Store(g, settings.output); err != nil {
			log.Fatalf("unable to store file %q: %v", g.Path(), err)
		}
		delete(files, g.Path())
		count++
	}

	for _, a := range autoPicks {
		slog.Debug("scp", slog.String("store", a.Path()))
		if err := Store(a, settings.output); err != nil {
			log.Fatalf("unable to store scautopick profile %s: %v", a.Key(), err)
		}
		delete(files, a.Path())
		count++
	}

	for k, v := range stationMap {
		for _, m := range unmatch {
			ok, err := filepath.Match(m, k)
			if err != nil {
				log.Fatalf("unable to match file %q <=> %q", m, k)
			}
			if ok {
				continue
			}

			slog.Debug("scp", slog.String("store", v.Path()))
			if err := Store(v, settings.output); err != nil {
				log.Fatalf("unable to store file %q: %v", v.Path(), err)
			}

			delete(files, v.Path())

			count++
		}
	}

	for k, v := range files {
		slog.Info("scp", slog.String("remove", k))
		if err := os.Remove(v); err != nil {
			log.Fatalf("unable to remove file %q: %v", v, err)
		}
	}

	slog.Info("scp", slog.Int("found", count), slog.Int("removed", len(files)))
}
