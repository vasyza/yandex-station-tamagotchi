package weather

import (
	"context"
	"crypto/tls"
	"crypto/x509"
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
	androidCACertsDir = "/system/etc/security/cacerts"
	refreshInterval   = 30 * time.Minute
)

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

func newHTTPClient() *http.Client {
	dialer := &net.Dialer{Timeout: 8 * time.Second}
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

func fetchCurrent(ctx context.Context, client *http.Client, lat, lon float64) (Event, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.1f&longitude=%.1f&current=weather_code,is_day",
		lat, lon,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Event{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return Event{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Event{}, fmt.Errorf("open-meteo status %d", resp.StatusCode)
	}
	var payload openMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return Event{}, err
	}
	return Event{
		Kind: MapOpenMeteoCode(payload.Current.WeatherCode, payload.Current.IsDay),
		Code: payload.Current.WeatherCode,
	}, nil
}

func resolveCoords(geosyncPath string, latOverride, lonOverride float64) (float64, float64) {
	if !math.IsNaN(latOverride) && !math.IsNaN(lonOverride) {
		return math.Round(latOverride*10) / 10, math.Round(lonOverride*10) / 10
	}
	if geosyncPath != "" {
		if b, err := os.ReadFile(geosyncPath); err == nil {
			if lat, lon, ok := ParseGeosyncCoords(b); ok {
				return lat, lon
			}
		}
	}
	return DefaultFallbackLat, DefaultFallbackLon
}

func RunWatcher(ctx context.Context, geosyncPath string, latOverride, lonOverride float64, logger *log.Logger, out chan<- Event) {
	client := newHTTPClient()
	for ctx.Err() == nil {
		lat, lon := resolveCoords(geosyncPath, latOverride, lonOverride)
		ev, err := fetchCurrent(ctx, client, lat, lon)
		wait := refreshInterval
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
