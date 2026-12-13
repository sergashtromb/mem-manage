// Package explore provides an interactive file system explorer using Bubble Tea.
// It allows browsing directories with arrow keys, sorting, and visual size bars.
package explore

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// SortMode controls how items are sorted.
type SortMode int

const (
	SortByName SortMode = iota
	SortBySize
	SortByTime
)

// Item represents a file or folder in the explorer.
type Item struct {
	Path      string
	Name      string
	Size      int64
	IsDir     bool
	ModTime   time.Time
	FileCount int
}

// FilterValue implements list.Item.
func (i Item) FilterValue() string {
	return i.Name
}

// ItemDelegate implements list.ItemDelegate for custom rendering.
type ItemDelegate struct {
	width int
}

func (d ItemDelegate) Height() int                          { return 1 }
func (d ItemDelegate) Spacing() int                         { return 0 }
func (d ItemDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	it, ok := item.(Item)
	if !ok {
		return
	}

	selected := index == m.Index()

	// Icon
	icon := "📄 "
	if it.IsDir {
		icon = "📁 "
	}

	// Name
	nameStyle := lipgloss.NewStyle()
	if selected {
		nameStyle = nameStyle.Bold(true)
	}
	name := nameStyle.Render(it.Name)

	// Size bar for directories
	var sizeStr string
	if it.IsDir {
		bar := renderSizeBar(it.Size, d.width)
		sizeStr = lipgloss.NewStyle().Width(30).Render(bar)
	} else {
		sizeStr = lipgloss.NewStyle().Width(30).Align(lipgloss.Right).Render(formatSize(it.Size))
	}

	// File count for directories
	var extra string
	if it.IsDir {
		extra = lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(fmt.Sprintf(" (%d files)", it.FileCount))
	}

	// Selected style
	if selected {
		prefix := lipgloss.NewStyle().Foreground(lipgloss.Color("168")).Render("▸ ")
		fmt.Fprintf(w, "%s%s%s %s%s", prefix, icon, name, sizeStr, extra)
		return
	}

	// Normal style
	prefix := "  "
	fmt.Fprintf(w, "%s%s%s %s%s", prefix, icon, name, sizeStr, extra)
}

func (d ItemDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	return nil
}

// renderSizeBar creates a proportional bar for visual size representation.
func renderSizeBar(size int64, maxWidth int) string {
	if size <= 0 {
		return strings.Repeat("░", maxWidth)
	}

	// Find max size for scaling (we'll use a heuristic)
	maxSize := int64(100 * 1024 * 1024) // 100 MB default max
	if size > maxSize {
		maxSize = size
	}

	// Calculate bar length
	barLen := int(float64(size) / float64(maxSize) * float64(maxWidth))
	if barLen < 1 {
		barLen = 1
	}

	// Color based on size
	var color lipgloss.Color
	switch {
	case size < 10*1024*1024: // < 10 MB
		color = lipgloss.Color("42") // green
	case size < 100*1024*1024: // < 100 MB
		color = lipgloss.Color("190") // yellow
	default:
		color = lipgloss.Color("203") // red
	}

	bar := strings.Repeat("█", barLen)
	return lipgloss.NewStyle().Foreground(color).Render(bar)
}

// Model is the Bubble Tea model for the file explorer.
type Model struct {
	list        list.Model
	dir         string
	sortMode    SortMode
	spinner     spinner.Model
	loading     bool
	err         error
	statusStyle lipgloss.Style
	headerStyle lipgloss.Style
}

// New creates a new explorer model for the given directory.
func New(startDir string) (*Model, error) {
	absDir, err := filepath.Abs(startDir)
	if err != nil {
		return nil, fmt.Errorf("resolve path: %w", err)
	}

	if _, err := os.Stat(absDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("directory %q does not exist", absDir)
	}

	// Spinner for loading state
	spinnerModel := spinner.New()
	spinnerModel.Spinner = spinner.Line
	spinnerModel.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	// Create list
	items := make([]list.Item, 0)
	delegate := ItemDelegate{width: 20}
	l := list.New(items, delegate, 80, 24)
	l.Title = "Windisk Explorer"
	l.SetShowHelp(false)
	l.Styles.StatusBar = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
	l.Styles.Title = lipgloss.NewStyle().
		Foreground(lipgloss.Color("168")).
		Bold(true)

	m := &Model{
		list:        l,
		dir:         absDir,
		sortMode:    SortByName,
		spinner:     spinnerModel,
		statusStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		headerStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("168")).Bold(true),
	}

	return m, nil
}

// Init initializes the model.
func (m *Model) Init() tea.Cmd {
	m.loading = true
	return m.loadDirectory()
}

// loadDirectory loads and sorts items in the current directory.
func (m *Model) loadDirectory() tea.Cmd {
	return func() tea.Msg {
		entries, err := m.readDirectory(m.dir)
		if err != nil {
			return errMsg{err}
		}

		sortItems(entries, m.sortMode)

		items := make([]list.Item, len(entries))
		for i, e := range entries {
			items[i] = Item(e)
		}

		m.list.SetItems(items)
		m.loading = false
		return listMsg{}
	}
}

// readDirectory reads all entries in the directory.
func (m *Model) readDirectory(dir string) ([]Item, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var dirs, files []Item

	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue
		}

		// Skip symlinks
		if info.Mode()&os.ModeSymlink != 0 {
			continue
		}

		item := Item{
			Path:    filepath.Join(dir, e.Name()),
			Name:    e.Name(),
			Size:    info.Size(),
			IsDir:   e.IsDir(),
			ModTime: info.ModTime(),
		}

		if e.IsDir() {
			// Count files in directory
			subEntries, err := os.ReadDir(item.Path)
			if err == nil {
				count := 0
				totalSize := int64(0)
				for _, se := range subEntries {
					si, err := se.Info()
					if err == nil {
						count++
						totalSize += si.Size()
					}
				}
				item.FileCount = count
				item.Size = totalSize
			}
			dirs = append(dirs, item)
		} else {
			files = append(files, item)
		}
	}

	// Dirs first, then files
	items := make([]Item, 0, len(dirs)+len(files))
	items = append(items, dirs...)
	items = append(items, files...)

	return items, nil
}

// Update handles messages.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetWidth(msg.Width)
		m.list.SetHeight(msg.Height - 4)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit

		case "enter":
			return m.maybeEnter()

		case "backspace":
			return m.goUp()

		case "s":
			return m.toggleSort()

		case "up", "k":
			var cmd tea.Cmd
			m.list, cmd = m.list.Update(msg)
			return m, cmd

		case "down", "j":
			var cmd tea.Cmd
			m.list, cmd = m.list.Update(msg)
			return m, cmd

		case "pgup", "u":
			return m.handlePageUp()

		case "pgdn", "d":
			return m.handlePageDown()
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// handlePageUp scrolls up one page.
func (m *Model) handlePageUp() (tea.Model, tea.Cmd) {
	current := m.list.Index()
	pageSize := m.list.Height()
	newIndex := current - pageSize
	if newIndex < 0 {
		newIndex = 0
	}
	m.list.Select(newIndex)
	return m, nil
}

// handlePageDown scrolls down one page.
func (m *Model) handlePageDown() (tea.Model, tea.Cmd) {
	current := m.list.Index()
	pageSize := m.list.Height()
	newIndex := current + pageSize
	items := m.list.Items()
	if newIndex >= len(items) {
		newIndex = len(items) - 1
	}
	m.list.Select(newIndex)
	return m, nil
}

// maybeEnter navigates into the selected directory.
func (m *Model) maybeEnter() (tea.Model, tea.Cmd) {
	selected, ok := m.list.SelectedItem().(Item)
	if !ok || !selected.IsDir {
		return m, nil
	}

	m.dir = selected.Path
	m.loading = true
	return m, m.loadDirectory()
}

// goUp navigates to the parent directory.
func (m *Model) goUp() (tea.Model, tea.Cmd) {
	vol := filepath.VolumeName(m.dir)
	parent := filepath.Dir(m.dir)
	if parent == "." || parent == "/" || parent == vol {
		return m, nil
	}

	m.dir = parent
	m.loading = true
	return m, m.loadDirectory()
}

// toggleSort cycles through sort modes.
func (m *Model) toggleSort() (tea.Model, tea.Cmd) {
	m.sortMode++
	if m.sortMode > SortByTime {
		m.sortMode = SortByName
	}
	return m, m.loadDirectory()
}

// View renders the view.
func (m *Model) View() string {
	var b strings.Builder

	// Header
	b.WriteString(m.headerStyle.Render("🗂  Windisk Explorer — Interactive Directory Browser\n"))
	b.WriteString(m.headerStyle.Render(strings.Repeat("─", 70)) + "\n\n")

	// Loading state
	if m.loading {
		b.WriteString(m.spinner.View() + " Loading...\n\n")
	}

	// List
	b.WriteString(m.list.View() + "\n")

	// Status bar
	b.WriteString(m.statusStyle.Render(fmt.Sprintf("📂 %s", m.dir)))
	b.WriteString("\n\n")

	// Help
	b.WriteString(m.statusStyle.Render("↑↓ Navigate  │  Enter Open  │  ← Back  │  S Sort  │  PgUp/PgDn Page  │  Q Quit"))
	b.WriteString("\n")

	// Sort mode indicator
	sortLabel := "Name"
	switch m.sortMode {
	case SortBySize:
		sortLabel = "Size"
	case SortByTime:
		sortLabel = "Time"
	}
	b.WriteString(m.statusStyle.Render(fmt.Sprintf("  Sort: %s", sortLabel)))

	return b.String()
}

// Err returns any error that occurred.
func (m *Model) Err() error {
	return m.err
}

// sortItems sorts items based on the current sort mode.
func sortItems(items []Item, mode SortMode) {
	switch mode {
	case SortByName:
		sort.Slice(items, func(i, j int) bool {
			// Dirs first, then alphabetically
			if items[i].IsDir != items[j].IsDir {
				return items[i].IsDir
			}
			return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
		})
	case SortBySize:
		sort.Slice(items, func(i, j int) bool {
			// Dirs first, then by size descending
			if items[i].IsDir != items[j].IsDir {
				return items[i].IsDir
			}
			return items[i].Size > items[j].Size
		})
	case SortByTime:
		sort.Slice(items, func(i, j int) bool {
			// Dirs first, then by time descending
			if items[i].IsDir != items[j].IsDir {
				return items[i].IsDir
			}
			return items[i].ModTime.After(items[j].ModTime)
		})
	}
}

// formatSize formats bytes to human-readable string.
func formatSize(bytes int64) string {
	const unit = 1024
	if bytes == 0 {
		return "0 B"
	}
	if bytes < 0 {
		return "-" + formatSize(-bytes)
	}

	units := []string{"B", "KB", "MB", "GB", "TB"}
	unitIndex := 0
	size := float64(bytes)
	for size >= unit && unitIndex < len(units)-1 {
		size /= unit
		unitIndex++
	}

	if unitIndex == 0 {
		return fmt.Sprintf("%d %s", int(size), units[unitIndex])
	}
	return fmt.Sprintf("%.1f %s", size, units[unitIndex])
}

// listMsg is a marker message for list updates.
type listMsg struct{}

// errMsg is a marker message for errors.
type errMsg struct{ err error }

// KeyMap defines custom key bindings.
type KeyMap struct {
	Open      key.Binding
	GoUp      key.Binding
	Sort      key.Binding
	PageUp    key.Binding
	PageDown  key.Binding
	Quit      key.Binding
}

func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Open, k.GoUp, k.Sort, k.PageUp, k.PageDown, k.Quit}
}

func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{{k.Open, k.GoUp, k.Sort, k.PageUp, k.PageDown, k.Quit}}
}
