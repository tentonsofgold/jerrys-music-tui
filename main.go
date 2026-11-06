package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net"
	"net/http"
	"os"
	"os/exec"
	_ "path/filepath"
	"strings"
	"sync"
	_ "time"

	"charm.land/bubbles/v2/progress"
	"charm.land/lipgloss/v2"

	tea "charm.land/bubbletea/v2"
	"github.com/disintegration/imaging"
	"github.com/dolmen-go/kittyimg"
	"github.com/raitonoberu/ytmusic"
	"golang.org/x/sys/unix"
)

type SearchStruct struct {
	input  string
	Height int
	Width  int
}

type SearchResults struct {
	SongID    string
	Title     string
	Thumbnail string
	Artist    string
	Album     string
}

type SongPicker struct {
	songs          []SearchResults
	cursorLocation int
	selectedSong   SearchResults
	height         int
	width          int
}

type searchingStruct struct {
	songs []SearchResults
	err   error
}

type fakefunc struct {
	query         string
	songs         []SearchResults
	cursor        int
	width         int
	height        int
	focusedWindow int
	searchPanel   bool
	err           string
	searching     bool
	welcome       bool
	progress      progress.Model
}

var (
	background = lipgloss.Color("#000001")
	selected   = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#f752cd")).
			Bold(true).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("220")).
			Background(background)
	nonselected = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ffffff")).
			Bold(true)

	msgBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("220")).
		Background(background).
		Padding(0, 2)

	searchingboxes = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#FF0000")).
			Background(background).
			Padding(0, 1)

	panelboxes = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#ffcc00")).
			Background(background).
			Padding(1)
	welcomeTitle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5decff")).
			Background(background).
			Bold(true).
			Align(lipgloss.Center)

	title = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#ffcc00")).
		Background(background).
		Bold(true)

	infoStyle = lipgloss.NewStyle().
			Bold(true).
			Background(background)
	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			Render
)

var (
	locker sync.Mutex
	cmd    *exec.Cmd
)

func mpvControl(controls ...any) {
	x, y := net.Dial("unix", "/tmp/mpv-socket")
	if y != nil {
		return
	}
	defer x.Close()

	json.NewEncoder(x).Encode(map[string]any{"command": controls})
}

func StopZeMusic() {
	locker.Lock()
	defer locker.Unlock()

	if cmd != nil && cmd.Process != nil {
		cmd.Process.Kill()
		cmd.Process.Wait()
		cmd = nil
	}
}

func PlayZeMusic(URL string) error {
	play := exec.Command(
		"mpv",
		"--no-terminal",
		"--no-video",
		"--input-ipc-server=/tmp/mpv-socket",
		"--no-config",
		URL,
	)
	locker.Lock()
	defer locker.Unlock()

	if err := play.Start(); err != nil {
		return err
	}
	cmd = play
	return nil
}

func (m SearchStruct) Init() tea.Cmd {
	return nil
}

func (m SearchStruct) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Height = msg.Height
		m.Width = msg.Width
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "enter":
			return m, tea.Quit

		case "backspace":
			if len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}
		default:
			keys := msg.String()
			if keys == "space" {
				m.input += " "
			} else if len(msg.Text) > 0 {
				m.input += string(msg.Text)
			}
		}
	}
	return m, nil
}

func (m SearchStruct) View() tea.View {

	var box = lipgloss.NewStyle().
		Height(m.Height).
		Width(m.Width).
		Border(lipgloss.RoundedBorder()).
		Background(background).
		BorderForeground(lipgloss.Color("220")).
		Align(lipgloss.Center).
		AlignVertical(lipgloss.Center)

	var s strings.Builder
	s.WriteString("What song do you want to listen?\n")
	s.WriteString(m.input)
	return tea.NewView(box.Render(s.String()))
}

func YTMSearch(query string) ([]SearchResults, error) {
	x, err := ytmusic.TrackSearch(query).Next()
	if err != nil {
		return nil, err
	}
	var songs []SearchResults
	for _, y := range x.Tracks {
		if len(songs) >= 10 {
			break
		}
		artist := "NA"
		if len(y.Artists) > 0 {
			artist = y.Artists[0].Name
		}
		Album := "NA"
		if len(y.Album.Name) > 0 {
			Album = y.Album.Name
		}
		songs = append(songs, SearchResults{
			SongID:    y.VideoID,
			Title:     y.Title,
			Thumbnail: "https://i.ytimg.com/vi/" + y.VideoID + "/maxresdefault.jpg",
			Artist:    artist,
			Album:     Album,
		})
		if len(songs) == 0 {
			return nil, fmt.Errorf("No Results")
		}
	}
	return songs, nil
}

func GetWinSize() (int, int) {
	winsize, err := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ)
	if err != nil || winsize.Col == 0 || winsize.Row == 0 || winsize.Xpixel == 0 || winsize.Ypixel == 0 {
		return 10, 20
	}
	return int(winsize.Xpixel / winsize.Col), int(winsize.Ypixel / winsize.Row)
}

func imagePlacing(terminalW, terminalH int) (px, cols, rows int) {
	width, height := GetWinSize()
	maxwidth := terminalW/2 - 6
	maxheight := terminalH - 10

	px = min(maxwidth*width, maxheight*height)
	px = min(px, 300)
	if px < 1 {
		px = 1
	}
	cols = px / width
	rows = (px/height - 1) / width
	return
}

func ThumbnailImage(ImageURL string, Width, Height int) error {
	if ImageURL == "" {
		return fmt.Errorf("No image URL provided")
	}
	x, err := http.Get(ImageURL)
	if err != nil {
		return err
	}
	defer x.Body.Close()

	if x.StatusCode != http.StatusOK {
		return fmt.Errorf("Status not okay: %s", x.Status)
	}
	img, _, err := image.Decode(x.Body)
	if err != nil {
		return err
	}

	px, _, _ := imagePlacing(Width, Height)
	img = imaging.Fill(img, px, px, imaging.Center, imaging.Lanczos)

	var imagePosition bytes.Buffer
	if err := kittyimg.Fprintln(&imagePosition, img); err != nil {
		return err
	}
	row := 3
	col := (Width / 2) + 4
	fmt.Print("\033_Ga=d\033\\")
	fmt.Print("\0337")
	fmt.Printf("\033[%d;%dH", row, col)
	_, _ = imagePosition.WriteTo(os.Stdout)
	fmt.Print("\0338")
	return nil
}

func (m SongPicker) Init() tea.Cmd {
	return nil
}

func (m SongPicker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.width = msg.Width
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.cursorLocation > 0 {
				m.cursorLocation--
			}

		case "down", "j":
			if m.cursorLocation < len(m.songs)-1 {
				m.cursorLocation++
			}
		case "enter", "space", "right":
			m.selectedSong = m.songs[m.cursorLocation]
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m SongPicker) View() tea.View {
	var box = lipgloss.NewStyle().
		Height(m.height).
		Width(m.width).
		Border(lipgloss.RoundedBorder()).
		Background(background).
		BorderForeground(lipgloss.Color("220")).
		Align(lipgloss.Center).
		AlignVertical(lipgloss.Center)

	s := strings.Builder{}
	s.WriteString("Choose one : \n\n")

	for x, y := range m.songs {
		cursorLocation := " "

		if m.cursorLocation == x {
			cursorLocation = ">"
		}

		songChoose := fmt.Sprintf("%s %d %s", cursorLocation, x+1, y.Title)

		if m.cursorLocation == x {
			s.WriteString(selected.Render(songChoose + "\n"))
		} else {
			s.WriteString(nonselected.Render(songChoose + "\n"))
		}

	}
	return tea.NewView(box.Render(s.String()))
}

func (m fakefunc) Init() tea.Cmd {
	return nil
}

func searchingFunc(q string) tea.Cmd {
	return func() tea.Msg {
		songs, err := YTMSearch(q)
		return searchingStruct{songs, err}
	}
}

func (m fakefunc) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.width = msg.Width

		maxwidth := m.width/2 - 10

		m.progress.SetWidth(m.width/2 - 10)
		if m.progress.Width() > maxwidth {
			m.progress.SetWidth(maxwidth)
		}

		if len(m.songs) > 0 {
			ThumbnailImage(m.songs[m.cursor].Thumbnail, m.width, m.height)
		}
	case searchingStruct:
		m.searching = false
		m.welcome = true
		if msg.err != nil {
			m.songs = nil
			m.err = msg.err.Error()
		} else {
			m.songs = msg.songs
			m.cursor = 0
			m.err = ""
			if len(m.songs) > 0 {
				ThumbnailImage(m.songs[0].Thumbnail, m.width, m.height)
			}
		}

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.searchPanel {
			switch msg.String() {
			case "esc":
				m.searchPanel = false
				return m, nil
			case "enter":
				if strings.TrimSpace(m.query) != "" {
					m.searchPanel = false
					m.searching = true
					return m, searchingFunc(m.query)
				}
				return m, nil
			case "backspace":
				if len(m.query) > 0 {
					m.query = m.query[:len(m.query)-1]
				}
				return m, nil
			case "space":
				m.query += " "
				return m, nil
			default:
				if len(msg.Text) > 0 {
					m.query += string(msg.Text)
				}
				return m, nil
			}
		}
		switch msg.String() {
		case " ", "space":
			mpvControl("cycle", "pause")
		case "right":
			mpvControl("seek", 5, "exact")
		case "left":
			mpvControl("seek", -5, "exact")
		case "m":
			mpvControl("cycle", "mute")
		case "q":
			return m, tea.Quit
		case "/":
			m.query = ""
			m.searchPanel = true
			return m, nil
		case "tab":
			m.focusedWindow = (m.focusedWindow + 1) % 3
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
			if len(m.songs) > 0 {
				ThumbnailImage(m.songs[m.cursor].Thumbnail, m.width, m.height)
			}
		case "down", "j":
			if len(m.songs) > 0 && m.cursor < len(m.songs)-1 {
				m.cursor++
			}
			if len(m.songs) > 0 {
				ThumbnailImage(m.songs[m.cursor].Thumbnail, m.width, m.height)
			}
		case "enter", "p":
			if len(m.songs) > 0 && m.cursor >= 0 && m.cursor < len(m.songs) {
				VideoURL := "https://www.youtube.com/watch?v=" + m.songs[m.cursor].SongID
				go PlayZeMusic(VideoURL)
			}
		}
	}
	return m, nil
}

func (m fakefunc) View() tea.View {

	searchboxActive := searchingboxes
	cont := "Search: " + m.query

	if m.searchPanel {
		searchboxActive = searchboxActive.BorderForeground(lipgloss.Color("#cc99ff"))
	}

	searchBox := searchboxActive.Width(m.width / 2).Render(cont)

	var fakeBuilder strings.Builder
	if m.searching {
		fakeBuilder.WriteString("Searching...")
	} else if !m.welcome {
		innerwidth := max(m.width/2-4, 0)
		fakeBuilder.WriteString(welcomeTitle.Width(innerwidth).Render("Jerry's Music TUI\n") + "\n\n")
		fakeBuilder.WriteString(title.Render("Press '/' to search") + "\n")
		fakeBuilder.WriteString(title.Render("Press 'q' or 'ctrl+c' to quit the TUI") + "\n")
	} else if len(m.songs) == 0 {
		fakeBuilder.WriteString("No results")
	} else {
		for x, y := range m.songs {
			cursor := "  "
			if m.cursor == x {
				cursor = "> "
				fakeBuilder.WriteString(selected.Render(fmt.Sprintf("%d", x+1), cursor+y.Title) + "\n")
			} else {
				fakeBuilder.WriteString(nonselected.Render(fmt.Sprintf("%d", x+1), cursor+y.Title) + "\n")
			}
		}
	}
	if m.err != "" {
		fakeBuilder.WriteString("\nError: " + m.err)
	}
	mainboxes := panelboxes.Width(m.width / 2).Height(m.height - 4).Render(fakeBuilder.String())

	leftPanel := lipgloss.JoinVertical(lipgloss.Left, searchBox, mainboxes)

	info := ""
	if len(m.songs) > 0 {
		s := m.songs[m.cursor]
		Album := s.Album
		if Album == "" {
			Album = "Unknown"
		}
		_, cols, _ := imagePlacing(m.width, m.height)
		padding := strings.Repeat(" ", cols+2)
		text := fmt.Sprintf("%s%s\n%s%s\n%s%s",
			padding, infoStyle.Render("Title :"+s.Title),
			padding, infoStyle.Render("Artist :"+s.Artist),
			padding, infoStyle.Render(""+Album),
		)
		info = text
	}

	rightPanel := panelboxes.Width(m.width / 2).Height(m.height - 1).Render(info)

	everything := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightPanel)
	x := tea.NewView(everything)
	x.AltScreen = true
	return x
}

func main() {
	x := tea.NewProgram(fakefunc{})
	if _, err := x.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	StopZeMusic()
}
