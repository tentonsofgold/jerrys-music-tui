// jerrys-music-tui
// Copyright (C) 2026 tentonsofgold
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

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
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/atotto/clipboard"
	"github.com/disintegration/imaging"
	"github.com/dolmen-go/kittyimg"
	"github.com/raitonoberu/ytmusic"
	"golang.org/x/sys/unix"
)

type mpvTime struct {
	Data  float64 `json:"data"`
	Error string  `json:"error"`
}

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
	isitplaying   bool
	whatisplaying string
	whatsthename  string
	pasued        bool
	cursorinmenu  int
	looping       bool
}

type tickMsg time.Time

var (
	background = lipgloss.Color("#000001")

	selected = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5decff")).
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

func turnintoreadeabletime(totaltime float64) (int, int) {
	total := int(totaltime)
	mins := total / 60
	seconds := total % 60
	return mins, seconds
}

func getMpv() (int, int, int, int, bool) {
	x, y := net.Dial("unix", "/tmp/mpv-socket")
	if y != nil {
		return 0, 0, 0, 0, false
	}
	defer x.Close()

	if err := json.NewEncoder(x).Encode(map[string]any{"command": []string{"get_property", "duration"}}); err != nil {
		return 0, 0, 0, 0, false
	}
	var duration mpvTime
	if err := json.NewDecoder(x).Decode(&duration); err != nil {
		return 0, 0, 0, 0, false
	}

	durMin, durSec := turnintoreadeabletime(duration.Data)
	if err := json.NewEncoder(x).Encode(map[string]any{"command": []string{"get_property", "time-pos"}}); err != nil {
		return 0, 0, 0, 0, false
	}
	var postime mpvTime
	if err := json.NewDecoder(x).Decode(&postime); err != nil {
		return 0, 0, 0, 0, false
	}
	postMin, posSec := turnintoreadeabletime(postime.Data)

	return durMin, durSec, postMin, posSec, true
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
	_ = os.Remove("/tmp/mpv-socket")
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
			deleteutf8 := []rune(m.input)
			if len(deleteutf8) > 0 {
				m.input = string(deleteutf8[:len(deleteutf8)-1])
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
	maxwidth := terminalW/4 - 6
	maxheight := terminalH - 10

	px = min(maxwidth*width, maxheight*height)
	px = min(px, 400)
	if px < 1 {
		px = 1
	}
	cols = px / width
	rows = px / height
	return
}

func ThumbnailImage(ImageURL string, Width, Height int) error {
	if ImageURL == "" {
		return fmt.Errorf("No image URL provided")
	}
	y := http.Client{Timeout: 3 * time.Second}
	x, err := y.Get(ImageURL)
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

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m fakefunc) Init() tea.Cmd {
	return tickCmd()
}

func searchingFunc(q string) tea.Cmd {
	return func() tea.Msg {
		songs, err := YTMSearch(q)
		return searchingStruct{songs, err}
	}
}

func (m fakefunc) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		return m, tickCmd()
	case tea.WindowSizeMsg:
		m.height = msg.Height
		m.width = msg.Width

		if len(m.songs) > 0 {
			go ThumbnailImage(m.songs[m.cursor].Thumbnail, m.width, m.height)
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
				go ThumbnailImage(m.songs[0].Thumbnail, m.width, m.height)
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
				deleteutf8 := []rune(m.query)
				if len(deleteutf8) > 0 {
					m.query = string(deleteutf8[:len(deleteutf8)-1])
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
		if m.focusedWindow == 1 {
			switch msg.String() {
			case "up", "k":
				if m.cursorinmenu > 0 {
					m.cursorinmenu--
				}
				return m, nil
			case "down", "j":
				if m.cursorinmenu < 3 {
					m.cursorinmenu++
				}
				return m, nil
			case "enter":
				url := ""
				if m.whatisplaying != "" {
					url = "https://www.youtube.com/watch?v=" + m.whatisplaying
				} else if len(m.songs) > 0 {
					url = "https://www.youtube.com/watch?v=" + m.songs[m.cursor].SongID
				}
				switch m.cursorinmenu {
				case 0:
					if m.isitplaying {
						mpvControl("cycle", "pause")
						m.pasued = !m.pasued
					} else if len(m.songs) > 0 {
						StopZeMusic()
						s := m.songs[m.cursor]
						m.whatisplaying = s.SongID
						m.whatsthename = s.Title
						go PlayZeMusic("https://www.youtube.com/watch?v=" + s.SongID)
						m.isitplaying = true
						m.pasued = false
						m.looping = false
					}
				case 1:
					if m.isitplaying {
						m.looping = !m.looping
						if m.looping {
							mpvControl("set_property", "loop-file", "inf")
						} else {
							mpvControl("set_property", "loop-file", "no")
						}
					}
				case 2:
					if url != "" {
						clipboard.WriteAll(url)
					}
				case 3:
					if url != "" {
						_ = exec.Command("xdg-open", url).Start()
					}
				}
				return m, nil
			}
		}
		switch msg.String() {
		case " ", "space":
			if m.isitplaying {
				mpvControl("cycle", "pause")
				m.pasued = !m.pasued
			}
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
			m.focusedWindow = (m.focusedWindow + 1) % 2
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
			if len(m.songs) > 0 {
				go ThumbnailImage(m.songs[m.cursor].Thumbnail, m.width, m.height)
			}
		case "down", "j":
			if len(m.songs) > 0 && m.cursor < len(m.songs)-1 {
				m.cursor++
			}
			if len(m.songs) > 0 {
				go ThumbnailImage(m.songs[m.cursor].Thumbnail, m.width, m.height)
			}
		case "enter", "p":
			_ = os.Remove("/tmp/mpv-socket")
			StopZeMusic()
			if len(m.songs) > 0 && m.cursor >= 0 && m.cursor < len(m.songs) {
				selected := m.songs[m.cursor]
				m.whatisplaying = selected.SongID
				m.whatsthename = selected.Title
				VideoURL := "https://www.youtube.com/watch?v=" + m.songs[m.cursor].SongID
				go PlayZeMusic(VideoURL)
				m.isitplaying = true
				m.pasued = false
				m.looping = false
				m.focusedWindow = 1
				m.cursorinmenu = 0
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
		fakeBuilder.WriteString(title.Render("Press 'up arrow/k' or 'down arrow/j' to navigate") + "\n")
		fakeBuilder.WriteString(title.Render("Press 'Enter/p' to play selected song") + "\n")
		fakeBuilder.WriteString(title.Render("Press 'Space' to pause/resume") + "\n")
		fakeBuilder.WriteString(title.Render("Press 'left arrow/right arrow' to seek backward/forward 5 seconds") + "\n")
		fakeBuilder.WriteString(title.Render("Press 'm' to mute/unmute") + "\n")
		fakeBuilder.WriteString(title.Render("Press 'Tab' to switch between song list and menu") + "\n")
		fakeBuilder.WriteString(title.Render("Press 'Enter' in menu to select an action") + "\n")
		fakeBuilder.WriteString(title.Render("Press 'q' or 'Ctrl+C' to quit the TUI") + "\n")
	} else if len(m.songs) == 0 {
		fakeBuilder.WriteString("No results")
	} else {
		for x, y := range m.songs {
			title := y.Title
			if len(y.Title) > 40 {
				title = title[:40] + "..."
			}
			if m.cursor == x && m.focusedWindow == 0 {
				fakeBuilder.WriteString(selected.Render(fmt.Sprintf("%d", x+1), title) + "\n")
			} else {
				fakeBuilder.WriteString(nonselected.Render(fmt.Sprintf("%d", x+1), title) + "\n")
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

		timeStr := ""
		if m.isitplaying && m.songs[m.cursor].SongID == m.whatisplaying {
			durMin, durSec, postMin, posSec, bool := getMpv()
			if !bool {
				m.isitplaying = false
				timeStr = " "
			} else if durMin > 0 || durSec > 0 {
				timeStr = fmt.Sprintf("%02d:%02d / %02d:%02d", postMin, posSec, durMin, durSec)
			} else {
				timeStr = "Loading..."
			}
		} else if m.isitplaying && m.songs[m.cursor].SongID != m.whatisplaying {
			durMin, durSec, postMin, posSec, bool := getMpv()
			whatisplaying := ""
			whatisplaying = m.whatsthename
			timeStr = fmt.Sprintf("Playing %s : %02d:%02d / %02d:%02d", whatisplaying, postMin, posSec, durMin, durSec)
			if !bool {
				m.isitplaying = false
				timeStr = ""
			}
		}

		text := fmt.Sprintf("Title : %s\n\nArtist : %s\n\nAlbum : %s\n\n%s",
			infoStyle.Render(s.Title),
			infoStyle.Render(s.Artist),
			infoStyle.Render(Album),
			infoStyle.Render(timeStr),
		)
		info = text
	}

	image := panelboxes.Width(m.width / 4).
		Height(m.height / 2).
		Render("")

	playorpause := "Play"
	if m.isitplaying {
		playorpause = "Pause"
		if m.pasued {
			playorpause = "Resume"
		}
	}
	toloop := "Play in loop"
	if m.looping {
		toloop = "Play in loop"
	}
	items := []string{playorpause, toloop, "Copy URL", "Open in browser"}

	var menu strings.Builder
	if len(m.songs) > 0 {
		for i, item := range items {
			if m.focusedWindow == 1 && m.cursorinmenu == i {
				menu.WriteString(selected.Width(m.width/4-4).Render(item) + "\n")
			} else {
				menu.WriteString(nonselected.Background(background).Width(m.width/4-4).Render(item) + "\n")
			}
		}
	}
	status := ""
	if m.pasued {
		status += "[PAUSED]\n"
	}
	if m.looping {
		status += "[LOOPING]\n"
	}
	w := m.width/4 - 4 - lipgloss.Width(menu.String())
	if w < 10 {
		w = 10
	}
	statuspart := lipgloss.NewStyle().Background(background).Width(w).Align(lipgloss.Right).Render(status)

	toppestright := panelboxes.Width(m.width / 4).Height(m.height / 4).Render(infoStyle.Render(info))
	selection := panelboxes.Width(m.width / 4).Height(m.height / 4).Render(lipgloss.JoinHorizontal(lipgloss.Top, menu.String(), statuspart))
	infos := lipgloss.JoinVertical(lipgloss.Left, toppestright, selection)

	rightTopPanel := lipgloss.JoinHorizontal(lipgloss.Left, image, infos)

	rightBottomPanel := panelboxes.Width(m.width - lipgloss.Width(rightTopPanel)).Height(m.height - lipgloss.Height(rightTopPanel)).Render("")

	rightside := lipgloss.JoinVertical(lipgloss.Top, rightTopPanel, rightBottomPanel)

	everything := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, rightside)
	x := tea.NewView(everything)
	x.AltScreen = true
	x.MouseMode = tea.MouseModeCellMotion
	return x
}

func main() {
	_ = os.Remove("/tmp/mpv-socket")
	x := tea.NewProgram(fakefunc{})
	if _, err := x.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	StopZeMusic()
}
