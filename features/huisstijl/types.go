package huisstijl

// Tokens bevat gedeelde waarden en de kleurwaarden per thema.
type Tokens struct {
	Shared map[string]string `json:"shared"`
	Light  map[string]string `json:"light"`
	Dark   map[string]string `json:"dark"`
}

const (
	cssHeader     = "/* Generated from tokens.json. Edit the JSON and regenerate. */\n"
	lightSelector = ":root,\n[data-fosyx-theme=\"light\"]"
	darkSelector  = "[data-fosyx-theme=\"dark\"]"
	cssPrefix     = "--fosyx-"
)

var sharedNames = [...]string{
	"font-sans", "font-mono",
	"font-size-sm", "font-size-md", "font-size-lg", "font-size-xl", "font-size-2xl",
	"line-height-tight", "line-height-normal",
	"space-1", "space-2", "space-3", "space-4", "space-6", "space-8", "space-12",
	"radius-sm", "radius-md", "radius-lg", "radius-pill",
	"shadow-sm", "shadow-md", "focus-width", "focus-offset",
}

var paletteNames = [...]string{
	"color-background", "color-surface", "color-surface-raised",
	"color-text", "color-text-muted",
	"color-primary", "color-secondary", "color-accent",
	"color-success", "color-warning", "color-error", "color-info",
	"color-on-fill", "focus-color",
}
