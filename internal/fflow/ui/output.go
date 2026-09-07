package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/dustin/go-humanize"
	"github.com/fatih/color"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

var (
	colorSuccess = color.New(color.FgGreen, color.Bold)
	colorError   = color.New(color.FgRed, color.Bold)
	colorInfo    = color.New(color.FgCyan)
	colorWarn    = color.New(color.FgYellow)
	colorTitle   = color.New(color.FgMagenta, color.Bold)
	colorMuted   = color.New(color.FgWhite, color.Faint)
)

func Success(msg string) {
	if quiet {
		return
	}
	colorSuccess.Fprintf(os.Stdout, "[OK] %s\n", msg)
}

func Successf(format string, args ...any) {
	if quiet {
		return
	}
	colorSuccess.Fprintf(os.Stdout, "[OK] "+format+"\n", args...)
}

func Error(msg string) {
	colorError.Fprintf(os.Stderr, "[ERROR] %s\n", msg)
}

func Errorf(format string, args ...any) {
	colorError.Fprintf(os.Stderr, "[ERROR] "+format+"\n", args...)
}

func Info(msg string) {
	if quiet {
		return
	}
	colorInfo.Fprintf(os.Stdout, "[INFO] %s\n", msg)
}

func Infof(format string, args ...any) {
	if quiet {
		return
	}
	colorInfo.Fprintf(os.Stdout, "[INFO] "+format+"\n", args...)
}

func Warn(msg string) {
	colorWarn.Fprintf(os.Stderr, "[WARN] %s\n", msg)
}

func Warnf(format string, args ...any) {
	colorWarn.Fprintf(os.Stderr, "[WARN] "+format+"\n", args...)
}

func Title(msg string) {
	if quiet {
		return
	}
	fmt.Println()
	colorTitle.Fprintf(os.Stdout, "%s\n", msg)
	colorMuted.Fprintf(os.Stdout, "%s\n", strings.Repeat("-", 50))
}

func Titlef(format string, args ...any) {
	if quiet {
		return
	}
	fmt.Println()
	colorTitle.Fprintf(os.Stdout, format+"\n", args...)
	colorMuted.Fprintf(os.Stdout, "%s\n", strings.Repeat("-", 50))
}

func PrintStatsTable(data map[string]string) {
	if quiet {
		return
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)

	t.Style().Options.DrawBorder = false
	t.Style().Options.SeparateHeader = false
	t.Style().Options.SeparateRows = false
	t.Style().Format.HeaderAlign = text.AlignLeft
	t.Style().Format.RowAlign = text.AlignLeft

	for key, value := range data {
		t.AppendRow([]any{
			colorMuted.Sprintf("  %s:", key),
			colorSuccess.Sprintf("%s", value),
		})
	}

	t.Render()
}

func FormatBytes(bytes int64) string {
	return humanize.IBytes(uint64(bytes))
}

func FormatNumber(n int64) string {
	return humanize.Comma(n)
}

func PrintKeyValue(key, value string) {
	if quiet {
		return
	}
	fmt.Printf("  %s %s\n", colorMuted.Sprintf("%s:", key), colorSuccess.Sprintf("%s", value))
}

func PrintSection(title string) {
	if quiet {
		return
	}
	fmt.Println()
	colorTitle.Fprintf(os.Stdout, "%s\n", title)
	colorMuted.Fprintf(os.Stdout, "%s\n", strings.Repeat("-", 50))
}
