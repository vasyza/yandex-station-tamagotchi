package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	defaultGeosyncPath     = "/data/data/com.yandex.io.sdk/files/data/geosync.state"
	androidCACertsDir      = "/system/etc/security/cacerts"
	weatherRefreshInterval = 30 * time.Minute
	defaultFallbackLat     = 55.8
	defaultFallbackLon     = 37.6
)

type WeatherKind int

const (
	WeatherNone WeatherKind = iota
	WeatherSun
	WeatherNight
	WeatherCloudy
	WeatherRain
	WeatherSnow
	WeatherStorm
)

func (w WeatherKind) String() string {
	switch w {
	case WeatherSun:
		return "sun"
	case WeatherNight:
		return "night"
	case WeatherCloudy:
		return "cloudy"
	case WeatherRain:
		return "rain"
	case WeatherSnow:
		return "snow"
	case WeatherStorm:
		return "storm"
	default:
		return "none"
	}
}

type WeatherEvent struct {
	Kind WeatherKind
	Code int
}

// parseGeosyncCoords extracts (lat, lon) from Yandex's geosync.state protobuf
// (wire prefix: 0x0a <len> 0x09 <float64 lat> 0x11 <float64 lon>) and rounds
// to 0.1 degree (~10 km) so only city-level coordinates are ever used.
func parseGeosyncCoords(data []byte) (lat, lon float64, ok bool) {
	if len(data) < 20 {
		return 0, 0, false
	}
	// Scan for the 0x09 <8B> 0x11 <8B> fixed64 pair inside the outer message.
	for i := 0; i+18 <= len(data); i++ {
		if data[i] != 0x09 || data[i+9] != 0x11 {
			continue
		}
		la := math.Float64frombits(binary.LittleEndian.Uint64(data[i+1 : i+9]))
		lo := math.Float64frombits(binary.LittleEndian.Uint64(data[i+10 : i+18]))
		if math.IsNaN(la) || math.IsInf(la, 0) || math.IsNaN(lo) || math.IsInf(lo, 0) {
			continue
		}
		if la >= -90 && la <= 90 && lo >= -180 && lo <= 180 && (la != 0 || lo != 0) {
			return math.Round(la*10) / 10, math.Round(lo*10) / 10, true
		}
	}
	return 0, 0, false
}

// mapOpenMeteoCode translates WMO weather codes + day/night flag into visual
// Tamagotchi background weather.
func mapOpenMeteoCode(code int, isDay int) WeatherKind {
	switch {
	case code == 0 || code == 1:
		if isDay == 0 {
			return WeatherNight
		}
		return WeatherSun
	case code == 2:
		if isDay == 0 {
			return WeatherNight
		}
		return WeatherSun
	case code == 3 || code == 45 || code == 48:
		return WeatherCloudy
	case (code >= 51 && code <= 67) || (code >= 80 && code <= 82):
		return WeatherRain
	case (code >= 71 && code <= 77) || code == 85 || code == 86:
		return WeatherSnow
	case code >= 95:
		return WeatherStorm
	default:
		return WeatherNone
	}
}

func detectDNSServer() string {
	if out, err := exec.Command("/system/bin/getprop", "net.dns1").Output(); err == nil {
		if ip := strings.TrimSpace(string(out)); net.ParseIP(ip) != nil {
			return net.JoinHostPort(ip, "53")
		}
	}
	return "1.1.1.1:53"
}

func loadAndroidRootCAs() *x509.CertPool {
	entries, err := os.ReadDir(androidCACertsDir)
	if err != nil || len(entries) == 0 {
		return nil
	}
	pool := x509.NewCertPool()
	loaded := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(androidCACertsDir, e.Name()))
		if err != nil {
			continue
		}
		if pool.AppendCertsFromPEM(b) {
			loaded++
		}
	}
	if loaded == 0 {
		return nil
	}
	return pool
}

func newWeatherHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: 8 * time.Second}
	// Static CGO_ENABLED=0 Go binaries on Android have no /etc/resolv.conf, so
	// attach a pure-Go UDP resolver using Android's net.dns1 property.
	if _, err := os.Stat("/etc/resolv.conf"); err != nil {
		dnsAddr := detectDNSServer()
		dialer.Resolver = &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
				d := net.Dialer{Timeout: 4 * time.Second}
				conn, err := d.DialContext(ctx, "udp", dnsAddr)
				if err != nil && dnsAddr != "1.1.1.1:53" {
					return d.DialContext(ctx, "udp", "1.1.1.1:53")
				}
				return conn, err
			},
		}
	}

	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if pool := loadAndroidRootCAs(); pool != nil {
		tlsCfg.RootCAs = pool
	}
	transport := &http.Transport{
		DialContext:         dialer.DialContext,
		TLSClientConfig:     tlsCfg,
		TLSHandshakeTimeout: 8 * time.Second,
		DisableKeepAlives:   true,
	}
	return &http.Client{
		Transport: transport,
		Timeout:   12 * time.Second,
	}
}

type openMeteoResponse struct {
	Current struct {
		WeatherCode int `json:"weather_code"`
		IsDay       int `json:"is_day"`
	} `json:"current"`
}

func fetchCurrentWeather(ctx context.Context, client *http.Client, lat, lon float64) (WeatherEvent, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.1f&longitude=%.1f&current=weather_code,is_day",
		lat, lon,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return WeatherEvent{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return WeatherEvent{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return WeatherEvent{}, fmt.Errorf("open-meteo status %d", resp.StatusCode)
	}
	var payload openMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return WeatherEvent{}, err
	}
	return WeatherEvent{
		Kind: mapOpenMeteoCode(payload.Current.WeatherCode, payload.Current.IsDay),
		Code: payload.Current.WeatherCode,
	}, nil
}

func resolveWeatherCoords(geosyncPath string, latOverride, lonOverride float64) (float64, float64) {
	if !math.IsNaN(latOverride) && !math.IsNaN(lonOverride) {
		return math.Round(latOverride*10) / 10, math.Round(lonOverride*10) / 10
	}
	if geosyncPath != "" {
		if b, err := os.ReadFile(geosyncPath); err == nil {
			if lat, lon, ok := parseGeosyncCoords(b); ok {
				return lat, lon
			}
		}
	}
	return defaultFallbackLat, defaultFallbackLon
}

func runWeatherWatcher(ctx context.Context, geosyncPath string, latOverride, lonOverride float64, logger *log.Logger, out chan<- WeatherEvent) {
	client := newWeatherHTTPClient()
	for ctx.Err() == nil {
		lat, lon := resolveWeatherCoords(geosyncPath, latOverride, lonOverride)
		ev, err := fetchCurrentWeather(ctx, client, lat, lon)
		wait := weatherRefreshInterval
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			logger.Printf("tamagotchi_weather_err err=%v", err)
			wait = 2 * time.Minute
		} else {
			logger.Printf("tamagotchi_weather_updated kind=%s code=%d", ev.Kind, ev.Code)
			select {
			case out <- ev:
			case <-ctx.Done():
				return
			}
		}

		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
