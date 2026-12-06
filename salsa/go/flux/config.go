// Package flux is a Go client for the local Flux Keyboard Polymath API.
package flux

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// LocalConfig contains only the nonsecret fields needed to connect to Polymath.
type LocalConfig struct {
	APIActive         bool   `json:"apiActive"`
	OpenPort          int    `json:"openPort"`
	PublicKeyLocation string `json:"publicKeyLocation"`
}

// DefaultConfigPath finds Polymath's keys.json on Linux, macOS, or Windows.
func DefaultConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch runtime.GOOS {
	case "linux":
		base := os.Getenv("XDG_DATA_HOME")
		if !filepath.IsAbs(base) {
			base = filepath.Join(home, ".local", "share")
		}
		return filepath.Join(base, "flux", "config", "keys.json"), nil
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "flux", "config", "keys.json"), nil
	case "windows":
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = filepath.Join(home, "AppData", "Local")
		}
		packages, err := filepath.Glob(filepath.Join(base, "Packages", "FluxGroup.FluxPolymath_*"))
		if err != nil || len(packages) == 0 {
			return "", errors.New("Polymath MSIX package not found")
		}
		sort.Strings(packages)
		return filepath.Join(packages[0], "LocalState", "flux", "config", "keys.json"), nil
	default:
		return "", fmt.Errorf("unsupported operating system %s", runtime.GOOS)
	}
}

// ReadLocalConfig reads Polymath's connection metadata without exposing stored API keys.
func ReadLocalConfig(path string) (LocalConfig, error) {
	if path == "" {
		var err error
		path, err = DefaultConfigPath()
		if err != nil {
			return LocalConfig{}, err
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return LocalConfig{}, fmt.Errorf("read Polymath config: %w", err)
	}
	var config LocalConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return LocalConfig{}, fmt.Errorf("parse Polymath config: %w", err)
	}
	if !config.APIActive || config.OpenPort < 1 || config.OpenPort > 65535 {
		return LocalConfig{}, errors.New("enable the API in Polymath Settings > API")
	}
	if config.PublicKeyLocation == "" {
		return LocalConfig{}, errors.New("Polymath has not written a TLS certificate location")
	}
	return config, nil
}

// OpenLocal constructs a TLS-verified client from Polymath's local configuration.
// Pass an empty configPath to use DefaultConfigPath. The API key is never read
// from keys.json; obtain one through Register or Polymath and store it yourself.
func OpenLocal(configPath, apiKey string) (*Client, error) {
	if configPath == "" {
		var err error
		configPath, err = DefaultConfigPath()
		if err != nil {
			return nil, err
		}
	}
	config, err := ReadLocalConfig(configPath)
	if err != nil {
		return nil, err
	}
	certPath := resolveWindowsCertificatePath(configPath, config.PublicKeyLocation)
	cert, err := readCertificate(certPath)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	tlsConfig := &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
	return &Client{
		baseURL: fmt.Sprintf("https://localhost:%d/v1", config.OpenPort),
		apiKey:  apiKey,
		tls:     tlsConfig,
		http: &http.Client{
			Timeout:   30 * time.Second,
			Transport: &http.Transport{TLSClientConfig: tlsConfig},
		},
	}, nil
}

func resolveWindowsCertificatePath(configPath, location string) string {
	if runtime.GOOS != "windows" {
		return location
	}
	if _, err := os.Stat(location); err == nil {
		return location
	}
	appData := os.Getenv("APPDATA")
	if appData == "" || configPath == "" {
		return location
	}
	rel, err := filepath.Rel(appData, location)
	if err != nil || strings.HasPrefix(rel, "..") {
		return location
	}
	packageDir := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(configPath))))
	return filepath.Join(packageDir, "LocalCache", "Roaming", rel)
}

func readCertificate(location string) (*x509.Certificate, error) {
	paths := []string{location}
	if info, err := os.Stat(location); err == nil && info.IsDir() {
		paths = nil
		for _, pattern := range []string{"*.pem", "*.crt"} {
			matches, _ := filepath.Glob(filepath.Join(location, pattern))
			paths = append(paths, matches...)
		}
		sort.Strings(paths)
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for len(data) > 0 {
			block, rest := pem.Decode(data)
			if block == nil {
				break
			}
			if block.Type == "CERTIFICATE" {
				cert, err := x509.ParseCertificate(block.Bytes)
				if err == nil {
					return cert, nil
				}
			}
			data = rest
		}
	}
	return nil, fmt.Errorf("no valid PEM certificate at %s", location)
}
