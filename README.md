<div align="center">
    <h1>Dosh</h1>
    <p>A lightweight terminal text editor written in Go.</p>
    <p>
        <img src="https://img.shields.io/badge/version-v0.1.0-4c1?style=flat-square"/>
        <img src="https://img.shields.io/badge/status-in%20development-orange?style=flat-square"/>
        <img src="https://img.shields.io/badge/platform-Linux-FCC624?style=flat-square&logo=linux&logoColor=black"/>
        <img src="https://img.shields.io/badge/language-Go-00ADD8?style=flat-square&logo=go&logoColor=white"/>
        <img src="https://img.shields.io/badge/license-MIT-6e7781?style=flat-square"/>
    </p>
</div>

---

## Table of Contents

- [Overview](#overview)
- [Showcase](#showcase)
- [Features](#features)
- [Roadmap](#roadmap)
    - [Core Editing](#core-editing)
    - [Terminal](#terminal)
    - [File Management](#file-management)
    - [Editor Features](#editor-features)
    - [Architecture](#architecture)
    - [Future](#future)
- [Project Structure](#project-structure)
- [Requirements](#requirements)
- [Running](#running)
    - [Clone the repository](#clone-the-repository)
    - [Run](#run)
    - [Test](#test)
- [Author](#author)
- [License](#license)

---

## Overview

**Dosh** is a lightweight terminal text editor written in **Go**.

The project focuses on building a simple and efficient editing environment from the ground up, with direct terminal interaction and a minimal dependency footprint.

Dosh currently provides basic text editing capabilities, including character insertion, deletion, line content deletion, cursor movement, word navigation, tab insertion, auto-indentation, multiline editing, soft line wrapping, Unicode text support, responsive layout resizing, screen scrolling, a status bar, file opening, file saving, new file creation, unsaved changes detection, overwrite confirmation, exit confirmation, text search with match highlighting, text replacement, and undo/redo.

> [!IMPORTANT]
> Dosh is under active development and may be unstable or contain bugs. Features are still being implemented and tested, so it is not recommended for editing important files yet.

---

## Showcase

<p align="center">
    <em>Dosh running in the terminal</em><br>
    <img src="./assets/screenshots/screenshot-01.png" alt="Dosh terminal text editor" width="100%"/>
</p>

---

## Features

- Terminal-based text editing
- Raw keyboard input
- Unicode text support
- Grapheme cluster-aware cursor movement
- Grapheme cluster-aware character deletion
- Character insertion
- Character deletion with Backspace
- Character deletion with Delete
- Backspace line merging
- Delete line merging
- Line content deletion with Ctrl + K
- Multiline text editing
- Horizontal cursor movement
- Vertical cursor movement
- Soft line wrapping at the terminal width
- Grapheme cluster-aware line wrapping
- Visual-line cursor navigation (Up / Down)
- Arrow key support
- Home and End navigation (per visual line)
- Word navigation
- Ctrl + Left / Ctrl + Right navigation
- Shift + Arrow selection
- Shift + Home / Shift + End selection
- Shift + Home / Shift + End selection (per visual line)
- Multi-line text selection
- Copy with Ctrl + C
- Cut with Ctrl + X
- Paste with Ctrl + V
- Delete selected text
- Delete key parsing
- ANSI terminal rendering
- Custom monochrome theme
- Line number gutter with current line highlight
- Clean terminal restoration on exit
- Vertical screen scrolling
- Status bar with cursor position and shortcuts
- File opening
- File saving with Ctrl + S
- New file creation
- Unsaved changes detection
- Overwrite confirmation
- Exit confirmation with unsaved changes
- Save status feedback
- ANSI terminal colors
- Text search with Ctrl + F
- Search match highlighting
- Cycle through search matches
- Text replacement with Ctrl + R
- Replace current match
- Replace all matches with Ctrl + A
- Undo with Ctrl + Z
- Redo with Ctrl + Y
- Tab insertion & auto-indentation on new lines
- Smart indentation backspace handling
- Responsive layout & terminal resizing support

---

## Roadmap

### Core Editing

| Feature                    | Status                      |
|:---------------------------|:----------------------------|
| Character insertion        | ████████████████████ `100%` |
| Character deletion         | ████████████████████ `100%` |
| Multiline editing          | ████████████████████ `100%` |
| Horizontal cursor movement | ████████████████████ `100%` |
| Vertical cursor movement   | ████████████████████ `100%` |
| Soft line wrapping         | ████████████████████ `100%` |
| Backspace line merging     | ████████████████████ `100%` |
| Delete character           | ████████████████████ `100%` |
| Delete line merging        | ████████████████████ `100%` |
| Home and End navigation    | ████████████████████ `100%` |
| Word navigation            | ████████████████████ `100%` |
| Line content deletion      | ████████████████████ `100%` |
| Unicode text support       | ████████████████████ `100%` |
| Tab & auto-indentation     | ████████████████████ `100%` |

### Terminal

| Feature                    | Status                      |
|:---------------------------|:----------------------------|
| Raw keyboard input         | ████████████████████ `100%` |
| ANSI terminal rendering    | ████████████████████ `100%` |
| Cursor positioning         | ████████████████████ `100%` |
| Terminal restoration       | ████████████████████ `100%` |
| Responsive layout resizing | ████████████████████ `100%` |
| Screen scrolling           | ████████████████████ `100%` |
| Status bar                 | ████████████████████ `100%` |

### File Management

| Feature                   | Status                      |
|:--------------------------|:----------------------------|
| Open files                | ████████████████████ `100%` |
| Save files                | ████████████████████ `100%` |
| Create new files          | ████████████████████ `100%` |
| Unsaved changes detection | ████████████████████ `100%` |
| Save As                   | ░░░░░░░░░░░░░░░░░░░░ `0%`   |

### Editor Features

| Feature                   | Status                      |
|:--------------------------|:----------------------------|
| Search                    | ████████████████████ `100%` |
| Search match highlighting | ████████████████████ `100%` |
| Undo and redo             | ████████████████████ `100%` |
| Line numbers              | ████████████████████ `100%` |
| Replace                   | ████████████████████ `100%` |
| Copy and paste            | ████████████████████ `100%` |
| Text selection            | ████████████████████ `100%` |
| Multiple file support     | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Configurable indentation  | ░░░░░░░░░░░░░░░░░░░░ `0%`   |

### Architecture

| Feature                   | Status                      |
|:--------------------------|:----------------------------|
| Editor module             | ████████████████████ `100%` |
| Input module              | ████████████████████ `100%` |
| Terminal module           | ████████████████████ `100%` |
| File module               | ████████████████████ `100%` |
| Clipboard module          | ████████████████████ `100%` |
| History module            | ████████████████████ `100%` |
| Rendering abstraction     | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Input command abstraction | ░░░░░░░░░░░░░░░░░░░░ `0%`   |
| Automated tests           | ████████████████████ `100%` |

### Future

| Feature                         | Status                    |
|:--------------------------------|:--------------------------|
| Syntax highlighting             | ░░░░░░░░░░░░░░░░░░░░ `0%` |
| Configuration file              | ░░░░░░░░░░░░░░░░░░░░ `0%` |
| Themes                          | ░░░░░░░░░░░░░░░░░░░░ `0%` |
| Plugin system                   | ░░░░░░░░░░░░░░░░░░░░ `0%` |
| Cross-platform terminal support | ░░░░░░░░░░░░░░░░░░░░ `0%` |

---

## Project Structure

```text
dosh/
├── cmd/
│   └── dosh/
│       └── main.go
├── internal/
│   ├── clipboard/
│   │   ├── clipboard.go
│   │   └── clipboard_test.go
│   ├── editor/
│   │   ├── editor.go
│   │   ├── grapheme.go
│   │   ├── grapheme_test.go
│   │   ├── helpers_test.go
│   │   ├── history.go
│   │   ├── history_test.go
│   │   ├── line.go
│   │   ├── search_test.go
│   │   ├── selection.go
│   │   ├── selection_test.go
│   │   ├── wrap.go
│   │   └── wrap_test.go
│   ├── file/
│   │   ├── file.go
│   │   └── file_test.go
│   ├── input/
│   │   ├── input.go
│   │   ├── key.go
│   │   ├── parser.go
│   │   └── parser_test.go
│   └── terminal/
│       ├── colors.go
│       ├── screen.go
│       └── screen_test.go
├── .gitignore
├── go.mod
├── go.sum
├── LICENSE
└── README.md
```

---

## Requirements

- Go 1.25.0 or later
- Linux Terminal

---

## Running

### Clone the repository

```bash
git clone https://github.com/avieira-dev/dosh.git
cd dosh
```

### Run

To start Dosh without opening a file:

```bash
go run ./cmd/dosh
```

To open an existing file:

```bash
go run ./cmd/dosh path/to/file.txt
```

### Test

To run the automated test suite:

```bash
go test ./...
```

---

## Author

**Alexandre Vieira**  
GitHub: [@avieira-dev](https://github.com/avieira-dev)

---

## License

Distributed under the `MIT License`. See the [LICENSE](LICENSE) file for details.