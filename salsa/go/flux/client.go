package flux

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Client talks to a single Polymath API server. It is safe for concurrent use.
type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
	tls     *tls.Config
}

// APIError preserves the endpoint, status, and server message without exposing
// the bearer token.
type APIError struct {
	Method  string
	Path    string
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Flux %s %s: HTTP %d: %s", e.Method, e.Path, e.Status, e.Message)
}

// NewClient constructs a client for a custom Polymath URL. The certificate must
// be the trusted Polymath PEM certificate; TLS verification is never disabled.
func NewClient(baseURL, apiKey string, certificatePEM []byte) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("base URL must be an https origin without path, query, or fragment")
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(certificatePEM) {
		return nil, errors.New("invalid Polymath PEM certificate")
	}
	tlsConfig := &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/") + "/v1",
		apiKey:  apiKey,
		tls:     tlsConfig,
		http: &http.Client{Timeout: 30 * time.Second,
			Transport: &http.Transport{TLSClientConfig: tlsConfig}},
	}, nil
}

func (c *Client) do(ctx context.Context, method, path string, payload, result any, authenticated bool) error {
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "monorepo-flux-go/1")
	req.Header.Set("Accept", "application/json")
	if method == http.MethodPost || method == http.MethodPut {
		req.Header.Set("Content-Type", "application/json")
	}
	if authenticated {
		if c.apiKey == "" {
			return errors.New("Flux API key is required")
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	response, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("Flux %s %s: %w", method, path, err)
	}
	defer response.Body.Close()
	const maxResponse = 1 << 20
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponse+1))
	if err != nil {
		return err
	}
	if len(data) > maxResponse {
		return errors.New("Flux response exceeded 1 MiB")
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		message := strings.TrimSpace(string(data))
		var server Message
		if json.Unmarshal(data, &server) == nil && server.Message != "" {
			message = server.Message
		}
		return &APIError{Method: method, Path: path, Status: response.StatusCode, Message: message}
	}
	if result != nil && len(data) != 0 {
		if text, ok := result.(*string); ok {
			*text = string(data)
		} else if err := json.Unmarshal(data, result); err != nil {
			return fmt.Errorf("decode Flux %s response: %w", path, err)
		}
	}
	return nil
}

func (c *Client) Check(ctx context.Context) error {
	return c.do(ctx, http.MethodGet, "/authentication/check", nil, nil, true)
}

func (c *Client) Register(ctx context.Context) (Message, error) {
	var response Message
	err := c.do(ctx, http.MethodPost, "/authentication/register", nil, &response, false)
	return response, err
}

func (c *Client) Docs(ctx context.Context) (string, error) {
	var response string
	err := c.do(ctx, http.MethodGet, "/docs", nil, &response, false)
	return response, err
}

func (c *Client) AddIcons(ctx context.Context, paths []string) (IconImportResponse, error) {
	if len(paths) == 0 {
		return IconImportResponse{}, errors.New("at least one icon path is required")
	}
	icons := make([]map[string]string, len(paths))
	for i, path := range paths {
		if !filepath.IsAbs(path) {
			return IconImportResponse{}, fmt.Errorf("icon path must be absolute: %s", path)
		}
		icons[i] = map[string]string{"file": path}
	}
	var response IconImportResponse
	err := c.do(ctx, http.MethodPost, "/config/addIcon", map[string]any{"icons": icons}, &response, true)
	return response, err
}

func (c *Client) SetKeyStyles(ctx context.Context, styles []KeyStyleChange) (Message, error) {
	if len(styles) == 0 {
		return Message{}, errors.New("at least one key style is required")
	}
	var response Message
	err := c.do(ctx, http.MethodPut, "/config/addKeystyleToAppearance", map[string]any{"styles": styles}, &response, true)
	return response, err
}

func (c *Client) ImportConfig(ctx context.Context, path string) (ImportResponse, error) {
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".flux") {
		return ImportResponse{}, errors.New("import path must be an absolute .flux file path")
	}
	var response ImportResponse
	err := c.do(ctx, http.MethodPost, "/config/import", map[string]string{"file": path}, &response, true)
	return response, err
}

func (c *Client) CreateGraph(ctx context.Context, graph GraphTile) (string, error) {
	if err := validateTile(graph.Title, graph.Index); err != nil {
		return "", err
	}
	if graph.Length < 1 || graph.Length > 100000 {
		return "", errors.New("graph length must be between 1 and 100000")
	}
	if len(graph.InitialValues) > graph.Length {
		return "", errors.New("initial values exceed graph length")
	}
	if len(graph.InitialValues) == 0 {
		return "", errors.New("initial values are required so the graph is visible when saved")
	}
	for _, value := range graph.InitialValues {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return "", errors.New("initial graph values must be finite")
		}
	}
	if err := validateAxis(graph.MinY, graph.MaxY); err != nil {
		return "", err
	}
	payload, err := toMap(graph)
	if err != nil {
		return "", err
	}
	payload["type"] = TileGraph
	var response Message
	if err := c.do(ctx, http.MethodPost, "/config/addGenericTile", payload, &response, true); err != nil {
		return "", err
	}
	if response.Message == "" {
		return "", errors.New("Flux did not return a graph tile ID")
	}
	return response.Message, nil
}

func (c *Client) CreateGrid(ctx context.Context, grid GridTile) (string, error) {
	if err := validateTile(grid.Title, grid.Index); err != nil {
		return "", err
	}
	if grid.GridConfig < 0 || grid.GridConfig > 6 {
		return "", errors.New("gridConfig must be between 1 and 6, or zero for the default")
	}
	if !hasCells(grid.Cells) {
		return "", errors.New("at least one grid cell is required")
	}
	payload, err := toMap(grid)
	if err != nil {
		return "", err
	}
	payload["type"] = TileGrid
	addCells(payload, grid.Cells)
	var response Message
	if err := c.do(ctx, http.MethodPost, "/config/addGenericTile", payload, &response, true); err != nil {
		return "", err
	}
	if response.Message == "" {
		return "", errors.New("Flux did not return a grid tile ID")
	}
	return response.Message, nil
}

func (c *Client) UpdateGraph(ctx context.Context, update GraphUpdate) error {
	if update.ID == "" {
		return errors.New("graph ID is required")
	}
	if update.CurrentValue != "" {
		value, err := strconv.ParseFloat(update.CurrentValue, 64)
		if err != nil {
			return fmt.Errorf("current value must be numeric: %w", err)
		}
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return errors.New("current value must be finite")
		}
	} else if update.Subtitle == "" && update.Unit == "" && update.SecondarySubtitle == "" && update.TimeUnit == "" && update.Color == "" && update.Leading == "" && update.Ending == "" && len(update.InitialValues) == 0 && update.StartAtZero == nil && update.MinY == nil && update.MaxY == nil {
		return errors.New("graph update must contain a value or field to change")
	}
	if err := validateAxis(update.MinY, update.MaxY); err != nil {
		return err
	}
	return c.updateTile(ctx, update)
}

func (c *Client) UpdateGrid(ctx context.Context, update GridUpdate) error {
	if update.ID == "" {
		return errors.New("grid ID is required")
	}
	payload := map[string]any{"id": update.ID}
	addCells(payload, update.Cells)
	if !hasCells(update.Cells) {
		return errors.New("at least one grid cell is required")
	}
	return c.updateTile(ctx, payload)
}

func (c *Client) updateTile(ctx context.Context, payload any) error {
	var response Message
	if err := c.do(ctx, http.MethodPut, "/config/updateGenericTile", payload, &response, true); err != nil {
		return err
	}
	if response.Message != "Module updated successfully" {
		return fmt.Errorf("Flux tile update: %s", response.Message)
	}
	return nil
}

func (c *Client) KeymapData(ctx context.Context) (KeymapData, error) {
	var response KeymapData
	err := c.do(ctx, http.MethodGet, "/config/keymapData", nil, &response, true)
	return response, err
}

func (c *Client) Save(ctx context.Context) (Message, error) {
	var response Message
	err := c.do(ctx, http.MethodPost, "/config/save", nil, &response, true)
	return response, err
}

func (c *Client) UpdateActiveProcess(ctx context.Context, process string) (Message, error) {
	var response Message
	err := c.do(ctx, http.MethodPost, "/config/updateActiveProcess", map[string]string{"process": process}, &response, true)
	return response, err
}

func (c *Client) UpdateInputLanguage(ctx context.Context, layout string) (Message, error) {
	var response Message
	err := c.do(ctx, http.MethodPost, "/config/updateInputLanguage", map[string]string{"layout": layout}, &response, true)
	return response, err
}

func (c *Client) UpdateProcesses(ctx context.Context, processes []string) (Message, error) {
	var response Message
	err := c.do(ctx, http.MethodPost, "/config/updateProcesses", map[string][]string{"processes": processes}, &response, true)
	return response, err
}

func validateTile(title string, index int) error {
	if strings.TrimSpace(title) == "" {
		return errors.New("tile title is required")
	}
	if index < 0 || index > 3 {
		return errors.New("tile index must be between 0 and 3")
	}
	return nil
}

func validateAxis(min, max *float64) error {
	for _, value := range []*float64{min, max} {
		if value != nil && (math.IsNaN(*value) || math.IsInf(*value, 0)) {
			return errors.New("graph axis bounds must be finite")
		}
	}
	if min != nil && max != nil && *min >= *max {
		return errors.New("graph minY must be below maxY")
	}
	return nil
}

func toMap(value any) (map[string]any, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func hasCells(cells [6]*GridCell) bool {
	for _, cell := range cells {
		if cell != nil {
			return true
		}
	}
	return false
}

func addCells(payload map[string]any, cells [6]*GridCell) {
	for i, cell := range cells {
		if cell != nil {
			payload["grid"+strconv.Itoa(i+1)] = cell
		}
	}
}
