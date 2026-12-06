package flux

import "encoding/json"

// TileType uses Polymath's API values. Graph is 1; Grid is 0.
type TileType int

const (
	TileGrid  TileType = 0
	TileGraph TileType = 1
)

type Message struct {
	Message string `json:"message"`
}

type GridCell struct {
	Title    string `json:"title,omitempty"`
	Value    string `json:"value,omitempty"`
	Unit     string `json:"unit,omitempty"`
	Subtitle string `json:"subTitle,omitempty"`
}

// GraphTile is a graph definition. InitialValues make the saved tile visible
// before any live updates arrive.
type GraphTile struct {
	Title             string    `json:"title"`
	Index             int       `json:"index"`
	Length            int       `json:"length"`
	Subtitle          string    `json:"subTitle,omitempty"`
	Unit              string    `json:"unit,omitempty"`
	SecondarySubtitle string    `json:"secondarySubtitle,omitempty"`
	TimeUnit          string    `json:"timeUnit,omitempty"`
	Color             Color     `json:"color,omitempty"`
	Leading           string    `json:"leading,omitempty"`
	Ending            string    `json:"ending,omitempty"`
	InitialValues     []float64 `json:"initialValues,omitempty"`
	StartAtZero       *bool     `json:"startAtZero,omitempty"`
	MinY              *float64  `json:"minY,omitempty"`
	MaxY              *float64  `json:"maxY,omitempty"`
}

type GridTile struct {
	Title      string       `json:"title"`
	Index      int          `json:"index"`
	GridConfig int          `json:"gridConfig,omitempty"`
	Cells      [6]*GridCell `json:"-"`
}

type GraphUpdate struct {
	ID                string    `json:"id"`
	CurrentValue      string    `json:"currentValue,omitempty"`
	Subtitle          string    `json:"subTitle,omitempty"`
	Unit              string    `json:"unit,omitempty"`
	SecondarySubtitle string    `json:"secondarySubtitle,omitempty"`
	TimeUnit          string    `json:"timeUnit,omitempty"`
	Color             Color     `json:"color,omitempty"`
	Leading           string    `json:"leading,omitempty"`
	Ending            string    `json:"ending,omitempty"`
	InitialValues     []float64 `json:"initialValues,omitempty"`
	StartAtZero       *bool     `json:"startAtZero,omitempty"`
	MinY              *float64  `json:"minY,omitempty"`
	MaxY              *float64  `json:"maxY,omitempty"`
}

type GridUpdate struct {
	ID    string       `json:"id"`
	Cells [6]*GridCell `json:"-"`
}

// Color values are the names recognized by Polymath.
type Color string

const (
	ColorLegend Color = "Legend"
	ColorRed    Color = "Red"
	ColorOrange Color = "Orange"
	ColorYellow Color = "Yellow"
	ColorLime   Color = "Lime"
	ColorGreen  Color = "Green"
	ColorCyan   Color = "Cyan"
	ColorBlue   Color = "Blue"
	ColorPurple Color = "Purple"
	ColorPink   Color = "Pink"
	ColorWhite  Color = "White"
)

type KeyModel struct {
	Width           float64 `json:"width"`
	FrameLayoutType string  `json:"frameLayoutType"`
	Row             int     `json:"row"`
	Index           int     `json:"index"`
}

type KeyAction struct {
	KeyCode   string          `json:"keyCode"`
	Modifiers json.RawMessage `json:"modifiers,omitempty"`
	Type      int             `json:"type"`
}

type KeymapEntry struct {
	Location KeyModel  `json:"location"`
	Action   KeyAction `json:"action"`
}

// KeymapData maps layer number to the keys in that layer.
type KeymapData struct {
	Message map[string][]KeymapEntry `json:"message"`
}

type KeyStyle struct {
	Style         LegendStyle `json:"style"`
	Label         string      `json:"label,omitempty"`
	Icon          *int        `json:"icon,omitempty"`
	IconAssetPath string      `json:"iconAssetPath,omitempty"`
}

// LegendStyle selects how a physical key is drawn.
type LegendStyle int

const (
	LegendAuto      LegendStyle = 0
	LegendDouble    LegendStyle = 1
	LegendIconLabel LegendStyle = 2
	LegendIconFull  LegendStyle = 3
	LegendBlank     LegendStyle = 6
	LegendShortcut  LegendStyle = 9
	LegendSingle    LegendStyle = 10
)

type KeyStyleChange struct {
	ProfileName string   `json:"profileName"`
	NewStyle    KeyStyle `json:"newStyle"`
	Model       KeyModel `json:"model"`
	Layer       int      `json:"layer"`
}

type IconImportResponse struct {
	Message   string   `json:"message"`
	IconPaths []string `json:"iconPaths"`
}

type ImportResponse struct {
	Message  string   `json:"message"`
	Profiles []string `json:"profiles"`
}

type ConfigChangeMessage struct {
	Route   string `json:"route"`
	Message string `json:"message,omitempty"`
}
