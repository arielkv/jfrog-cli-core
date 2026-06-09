package debuglogger

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
)

// ListDebugLoggersCommand implements "rt debug-logger list".
// It does not call any API — it prints the built-in preset catalog so users
// can discover preset names and the loggers they enable.
type ListDebugLoggersCommand struct {
	// Category optionally filters output to a single category.
	// Accepted values: "package-managers", "internal", "security", or "" for all.
	category string
}

func NewListDebugLoggersCommand() *ListDebugLoggersCommand {
	return &ListDebugLoggersCommand{}
}

func (c *ListDebugLoggersCommand) SetCategory(category string) *ListDebugLoggersCommand {
	c.category = category
	return c
}

func (c *ListDebugLoggersCommand) CommandName() string {
	return "rt_debug_logger_list"
}

// ServerDetails satisfies the commands.Command interface; this command needs no server.
func (c *ListDebugLoggersCommand) ServerDetails() (interface{}, error) {
	return nil, nil
}

func (c *ListDebugLoggersCommand) Run() error {
	presets := GetPresetsByCategory(c.category)
	if len(presets) == 0 {
		if c.category != "" {
			return fmt.Errorf("unknown category %q — valid values: %s, %s, %s",
				c.category, CategoryPackageManagers, CategoryInternal, CategorySecurity)
		}
		fmt.Println("No presets found.")
		return nil
	}

	// Sort by category then by ID for stable, predictable output.
	sort.Slice(presets, func(i, j int) bool {
		if presets[i].Category != presets[j].Category {
			return presets[i].Category < presets[j].Category
		}
		return presets[i].ID < presets[j].ID
	})

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

	currentCategory := ""
	for _, p := range presets {
		if p.Category != currentCategory {
			if currentCategory != "" {
				fmt.Fprintln(w)
			}
			fmt.Fprintf(w, "[ %s ]\n", strings.ToUpper(p.Category))
			fmt.Fprintf(w, "PRESET\tDESCRIPTION\tLOGGERS\tVERBOSE\n")
			fmt.Fprintf(w, "──────\t───────────\t───────\t───────\n")
			currentCategory = p.Category
		}

		loggerNames := make([]string, 0, len(p.Loggers))
		for _, l := range p.Loggers {
			loggerNames = append(loggerNames, fmt.Sprintf("%s [%s]", l.Name, l.Level))
		}

		verbose := ""
		if p.Verbose {
			verbose = "⚠ yes (--force required)"
		}

		// Print first logger on the same row as preset name; indent subsequent loggers.
		for i, loggerLine := range loggerNames {
			if i == 0 {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", p.ID, p.Description, loggerLine, verbose)
			} else {
				fmt.Fprintf(w, "\t\t%s\t\n", loggerLine)
			}
		}
	}

	return w.Flush()
}
