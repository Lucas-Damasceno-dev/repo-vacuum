package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Lucas-Damasceno-dev/repo-vacuum/internal/cleaner"
	"github.com/Lucas-Damasceno-dev/repo-vacuum/internal/model"
	"github.com/Lucas-Damasceno-dev/repo-vacuum/internal/scanner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type state int

const (
	stateScanning state = iota
	stateBrowsing
	stateConfirming
	stateDeleting
	stateFinished
)

type sortMode int

const (
	sortBySize sortMode = iota
	sortByDate
	sortByPath
)

// UI styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00D7D7"))

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF5FD2"))

	cursorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FF87")).
			Bold(true)

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262"))

	dangerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF5F5F"))

	successStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00FF87"))
)

// Model represents the Bubbletea UI state.
type Model struct {
	scanner      *scanner.Scanner
	entries      []model.ArtifactEntry
	filtered     []int // indices of filtered entries
	cursor       int
	state        state
	sortMode     sortMode
	filterInput  textinput.Model
	filtering    bool
	cleanResult  cleaner.CleanResult
	width        int
	height       int
	err          error
	statusMsg    string
}

// NewModel creates an initial TUI model.
func NewModel(sc *scanner.Scanner) Model {
	ti := textinput.New()
	ti.Placeholder = "filtrar por nome ou caminho..."
	ti.CharLimit = 100

	return Model{
		scanner:     sc,
		state:       stateScanning,
		sortMode:    sortBySize,
		filterInput: ti,
		cursor:      0,
	}
}

type scanDoneMsg struct {
	entries []model.ArtifactEntry
	err     error
}

type deleteDoneMsg struct {
	result cleaner.CleanResult
}

func (m Model) Init() tea.Cmd {
	return func() tea.Msg {
		entries, err := m.scanner.Scan(context.Background())
		return scanDoneMsg{entries: entries, err: err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case scanDoneMsg:
		m.state = stateBrowsing
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.entries = msg.entries
		m.applySort()
		m.rebuildFilter()
		return m, nil

	case deleteDoneMsg:
		m.cleanResult = msg.result
		m.state = stateFinished
		return m, nil

	case tea.KeyMsg:
		if m.filtering {
			switch msg.String() {
			case "enter", "esc":
				m.filtering = false
				m.filterInput.Blur()
				return m, nil
			default:
				var cmd tea.Cmd
				m.filterInput, cmd = m.filterInput.Update(msg)
				m.rebuildFilter()
				return m, cmd
			}
		}

		switch m.state {
		case stateBrowsing:
			switch msg.String() {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "k", "up":
				if m.cursor > 0 {
					m.cursor--
				}
			case "j", "down":
				if m.cursor < len(m.filtered)-1 {
					m.cursor++
				}
			case " ":
				if len(m.filtered) > 0 && m.cursor < len(m.filtered) {
					idx := m.filtered[m.cursor]
					m.entries[idx].Selected = !m.entries[idx].Selected
				}
			case "a":
				allSelected := true
				for _, idx := range m.filtered {
					if !m.entries[idx].Selected {
						allSelected = false
						break
					}
				}
				for _, idx := range m.filtered {
					m.entries[idx].Selected = !allSelected
				}
			case "s":
				m.sortMode = (m.sortMode + 1) % 3
				m.applySort()
				m.rebuildFilter()
			case "/":
				m.filtering = true
				m.filterInput.Focus()
				return m, textinput.Blink
			case "d":
				if m.selectedCount() > 0 {
					m.state = stateConfirming
				}
			case "r":
				m.state = stateScanning
				return m, m.Init()
			}

		case stateConfirming:
			switch msg.String() {
			case "y", "Y", "enter":
				m.state = stateDeleting
				selected := m.getSelectedEntries()
				return m, func() tea.Msg {
					res := cleaner.Clean(context.Background(), selected, false, 4)
					return deleteDoneMsg{result: res}
				}
			case "n", "N", "esc", "q":
				m.state = stateBrowsing
			}

		case stateFinished:
			switch msg.String() {
			case "q", "esc", "enter", "ctrl+c":
				return m, tea.Quit
			case "r":
				m.state = stateScanning
				return m, m.Init()
			}
		}
	}

	return m, nil
}

func (m *Model) selectedCount() int {
	count := 0
	for _, e := range m.entries {
		if e.Selected {
			count++
		}
	}
	return count
}

func (m *Model) selectedBytes() int64 {
	var total int64
	for _, e := range m.entries {
		if e.Selected {
			total += e.SizeBytes
		}
	}
	return total
}

func (m *Model) totalBytes() int64 {
	var total int64
	for _, e := range m.entries {
		total += e.SizeBytes
	}
	return total
}

func (m *Model) getSelectedEntries() []model.ArtifactEntry {
	var sel []model.ArtifactEntry
	for _, e := range m.entries {
		if e.Selected {
			sel = append(sel, e)
		}
	}
	return sel
}

func (m *Model) applySort() {
	sort.Slice(m.entries, func(i, j int) bool {
		switch m.sortMode {
		case sortBySize:
			return m.entries[i].SizeBytes > m.entries[j].SizeBytes
		case sortByDate:
			return m.entries[i].LastModified.After(m.entries[j].LastModified)
		case sortByPath:
			return m.entries[i].Path < m.entries[j].Path
		default:
			return m.entries[i].SizeBytes > m.entries[j].SizeBytes
		}
	})
}

func (m *Model) rebuildFilter() {
	q := strings.ToLower(m.filterInput.Value())
	m.filtered = m.filtered[:0]
	for i, e := range m.entries {
		if q == "" || strings.Contains(strings.ToLower(e.Path), q) || strings.Contains(strings.ToLower(e.ProjectName), q) {
			m.filtered = append(m.filtered, i)
		}
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = max(0, len(m.filtered)-1)
	}
}

func (m Model) View() string {
	var sb strings.Builder

	// Header
	title := titleStyle.Render(" REPO-VACUUM 🧹 ")
	sortDesc := "Tamanho"
	if m.sortMode == sortByDate {
		sortDesc = "Data"
	} else if m.sortMode == sortByPath {
		sortDesc = "Caminho"
	}

	stats := fmt.Sprintf(" Total: %s (%d itens) | Selecionado: %s (%d itens) | Ordenar: %s",
		model.HumanSize(m.totalBytes()), len(m.entries),
		model.HumanSize(m.selectedBytes()), m.selectedCount(),
		sortDesc,
	)

	sb.WriteString(title + headerStyle.Render(stats) + "\n\n")

	switch m.state {
	case stateScanning:
		sb.WriteString("🔍 Escaneando diretórios e calculando uso de disco...\n")
		return sb.String()

	case stateConfirming:
		sb.WriteString(dangerStyle.Render(fmt.Sprintf(
			"⚠️  CONFIRMAÇÃO DE DELEÇÃO:\n\n"+
				"Tem certeza que deseja apagar permanentemente %d pastas de artefatos (%s)?\n\n"+
				"Pressione [y/Enter] para confirmar ou [n/Esc] para cancelar.\n",
			m.selectedCount(), model.HumanSize(m.selectedBytes()),
		)))
		return sb.String()

	case stateDeleting:
		sb.WriteString("🗑️  Deletando artefatos selecionados com segurança...\n")
		return sb.String()

	case stateFinished:
		sb.WriteString(successStyle.Render("✨ LIMPEZA CONCLUÍDA COM SUCESSO!\n\n"))
		sb.WriteString(fmt.Sprintf("• Espaço recuperado: %s\n", model.HumanSize(m.cleanResult.BytesFreed)))
		sb.WriteString(fmt.Sprintf("• Pastas deletadas: %d\n", m.cleanResult.TotalDeleted))
		if m.cleanResult.Failed > 0 {
			sb.WriteString(dangerStyle.Render(fmt.Sprintf("• Falhas: %d\n", m.cleanResult.Failed)))
		}
		sb.WriteString("\nPressione [r] para escanear novamente ou [q] para sair.\n")
		return sb.String()

	case stateBrowsing:
		if m.filtering {
			sb.WriteString("Filtro: " + m.filterInput.View() + "\n\n")
		}

		if len(m.filtered) == 0 {
			sb.WriteString(dimStyle.Render("Nenhum artefato encontrado ou correspondente ao filtro.\n"))
		} else {
			// Render list with viewport
			start := max(0, m.cursor-10)
			end := min(len(m.filtered), start+20)

			for i := start; i < end; i++ {
				idx := m.filtered[i]
				entry := m.entries[idx]

				cursor := "  "
				if i == m.cursor {
					cursor = cursorStyle.Render("❯ ")
				}

				checkbox := "[ ]"
				if entry.Selected {
					checkbox = selectedStyle.Render("[✓]")
				}

				typeBadge := fmt.Sprintf("[%s]", entry.Type)
				sizeStr := fmt.Sprintf("%10s", model.HumanSize(entry.SizeBytes))
				timeStr := entry.LastModified.Format("02/01/2006")

				line := fmt.Sprintf("%s%s %-12s %s %s  %s/%s",
					cursor, checkbox, typeBadge, sizeStr, dimStyle.Render(timeStr),
					entry.ProjectName, filepath.Base(entry.Path),
				)

				if i == m.cursor {
					sb.WriteString(cursorStyle.Render(line) + "\n")
				} else {
					sb.WriteString(line + "\n")
				}
			}
		}

		// Footer controls
		sb.WriteString("\n" + dimStyle.Render("[↑/↓] Navegar | [Espaço] Selecionar | [a] Todos | [s] Ordenar | [/] Filtrar | [d] Limpar | [q] Sair"))
	}

	return sb.String()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
