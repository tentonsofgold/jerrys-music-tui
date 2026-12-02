# Jerry's Music TUI

> [!WARNING]
> This project is still under development
> 
> The final product may look or behave differently from the current version

A terminal music player for YouTube Music. Search for a song, browse the results with album art right in your terminal, and play it through `mpv`

Built with Go and the [Bubble Tea](https://charm.land/bubbletea) and [Lip Gloss](https://charm.land/lipgloss) libraries

## Features

- Search YouTube Music and browse the top results
- Thumbnail preview of the selected song
- Song Details
- Playback controls
- Vim-style navigation alongside the arrow keys

## Requirements

- Linux 
- Go (a recent version) to build from source
- [mpv](https://mpv.io/) for audio playback
- [yt-dlp](https://github.com/yt-dlp/yt-dlp) for mpv to play from the link
- A terminal that supports the Kitty graphics protocol (Kitty, WezTerm, Ghostty) for thumbnails
- A clipboard tool such as `xclip`, `xsel`, or `wl-clipboard` 

## Installation

### Option 1: Using Make

Clone the repository and build the binary file:

```sh
git clone https://github.com/tentonsofgold/jerrys-music-tui.git
cd jerrys-music-tui
make
```

This creates `jtui` an executable. If you want to use this system wide so you can run it from any directory you are on : 

```sh
sudo make install
```

By default it installs to `/usr/local/bin`

To uninstall:

```sh
sudo make uninstall
```

### Option 2: Using Go

Clone the repository and build with Go :

```sh
git clone https://github.com/tentonsofgold/jerrys-music-tui.git
cd jerrys-music-tui
go build -o jtui .
```

Run it from the cloned repository directory:

```sh
./jtui
```

To run it from anywhere, move the binary to a directory in your `PATH`:

```sh
sudo mv jtui /usr/local/bin/
```

## Usage

### Keybindings

| Key | Action |
| --- | --- |
| `/` | Open the search box |
| `↑` / `k` | Move up  |
| `↓` / `j` | Move down  |
| `Enter` / `p` | Play the selected song |
| `Space` | Pause / resume |
| `←` / `→` | Seek backward or forward 5 seconds |
| `m` | Mute / unmute |
| `Tab` | Switch focus between the song list and actions menu |
| `q` / `Ctrl+C` | Quit |

In the search box you can type your query press `Enter` to search or `Esc` to close it

## How It Works

- Search results come from YouTubeMusic through [`ytmusic`](https://github.com/raitonoberu/ytmusic) library
- Playback runs in an `mpv` subprocess controlled over an IPC socket at `/tmp/mpv-socket`
- Thumbnails are downloaded cropped to a square and rendered through Kitty Graphics Protocol

## Notes

- Run only one instance at a time. Because socket path is fixed
- An internet connection is required for search and playback
- If thumbnails look wrong or don't appear, your terminal probably doesn't support the Kitty graphics protocol
- If a song won't play make sure `mpv` and `yt-dlp` are installed and up to date

## License

Copyright (C) 2026 tentonsofgold

This program is free software, released under the [GNU General Public License v3.0](LICENSE) or (at your option) any later version. Licenses for third party dependencies are in the [`third_party_licenses`](third_party_licenses) directory
