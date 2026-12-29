module github.com/repobird/repobird-cli

go 1.25.0

require (
	github.com/charmbracelet/bubbles v0.21.0 // Pre-built UI components for Bubble Tea (text inputs, spinners, progress bars)
	github.com/charmbracelet/bubbletea v1.3.6 // Terminal UI framework based on Elm architecture - powers the TUI mode
	github.com/charmbracelet/lipgloss v1.1.0 // Terminal styling library for colors, borders, and layout in TUI
	github.com/spf13/cobra v1.9.1 // CLI framework for building commands and subcommands structure
	github.com/spf13/viper v1.20.1 // Configuration management - handles config files and environment variables
	github.com/stretchr/testify v1.10.0 // Testing toolkit with assertions and mocking capabilities
	github.com/zalando/go-keyring v0.2.6 // Secure credential storage using OS keychain (macOS, Windows, Linux)
	golang.org/x/term v0.34.0 // Terminal handling utilities for raw mode and terminal size detection
)

require (
	// Indirect dependencies (automatically included by Go modules)
	al.essio.dev/pkg/shellescape v1.5.1 // indirect; indirect - Shell command escaping for safe command execution
	github.com/atotto/clipboard v0.1.4 // indirect; indirect - Cross-platform clipboard access (used by Bubble Tea for copy/paste)
	github.com/aymanbagabas/go-osc52/v2 v2.0.1 // indirect; indirect - OSC52 terminal clipboard protocol support
	github.com/charmbracelet/colorprofile v0.2.3-0.20250311203215-f60798e515dc // indirect; indirect - Terminal color capability detection
	github.com/charmbracelet/x/ansi v0.10.1 // indirect - ANSI escape sequence utilities for Bubble Tea
	github.com/charmbracelet/x/cellbuf v0.0.13-0.20250311204145-2c3ea96c31dd // indirect; indirect - Cell buffer management for terminal rendering
	github.com/charmbracelet/x/term v0.2.1 // indirect; indirect - Terminal utilities for Bubble Tea framework
	github.com/cpuguy83/go-md2man/v2 v2.0.6 // indirect; indirect - Markdown to man page conversion (Cobra dependency)
	github.com/danieljoos/wincred v1.2.2 // indirect; indirect - Windows credential manager (go-keyring dependency)
	github.com/davecgh/go-spew v1.1.1 // indirect; indirect - Deep pretty printer for debugging (testify dependency)
	github.com/erikgeiser/coninput v0.0.0-20211004153227-1c3628e74d0f // indirect; indirect - Windows console input handling
	github.com/fsnotify/fsnotify v1.9.0 // indirect; indirect - File system notifications (Viper config watching)
	github.com/gdamore/encoding v1.0.1 // indirect; indirect - Character encoding support for terminals
	github.com/gdamore/tcell/v2 v2.6.0 // indirect; indirect - Terminal cell-based UI library (alternative to termbox)
	github.com/go-viper/mapstructure/v2 v2.4.0 // indirect; indirect - Struct to map decoding (Viper dependency)
	github.com/godbus/dbus/v5 v5.1.0 // indirect; indirect - D-Bus protocol for Linux keyring access
	github.com/inconshreveable/mousetrap v1.1.0 // indirect; indirect - Windows mouse event detection (Cobra dependency)
	github.com/ktr0731/go-ansisgr v0.1.0 // indirect; indirect - ANSI SGR (Select Graphic Rendition) parser
	github.com/ktr0731/go-fuzzyfinder v0.9.0 // indirect - Interactive fuzzy finder for repository selection fallback
	github.com/lucasb-eyer/go-colorful v1.2.0 // indirect; indirect - Color manipulation and conversion library
	github.com/mattn/go-isatty v0.0.20 // indirect; indirect - Terminal/TTY detection
	github.com/mattn/go-localereader v0.0.1 // indirect; indirect - Locale-aware input reader for terminals
	github.com/mattn/go-runewidth v0.0.16 // indirect; indirect - Unicode character width calculation for terminal display
	github.com/muesli/ansi v0.0.0-20230316100256-276c6243b2f6 // indirect; indirect - ANSI sequence parser and writer
	github.com/muesli/cancelreader v0.2.2 // indirect; indirect - Cancelable reader for terminal input
	github.com/muesli/termenv v0.16.0 // Terminal environment detection and styling
	github.com/nsf/termbox-go v1.1.1 // indirect; indirect - Terminal UI library (alternative backend)
	github.com/pelletier/go-toml/v2 v2.2.4 // indirect; indirect - TOML configuration format support (Viper dependency)
	github.com/pkg/errors v0.9.1 // indirect; indirect - Error handling with stack traces
	github.com/pmezard/go-difflib v1.0.0 // indirect; indirect - Diff algorithm implementation (testify dependency)
	github.com/rivo/uniseg v0.4.7 // indirect; indirect - Unicode text segmentation for proper character handling
	github.com/russross/blackfriday/v2 v2.1.0 // indirect; indirect - Markdown processor (Cobra help generation)
	github.com/sagikazarmark/locafero v0.10.0 // indirect; indirect - File system abstraction layer (Viper dependency)
	github.com/sahilm/fuzzy v0.1.1 // indirect - Fuzzy string matching for FZF search functionality
	github.com/sourcegraph/conc v0.3.1-0.20240121214520-5f936abd7ae8 // indirect; indirect - Structured concurrency utilities
	github.com/spf13/afero v1.14.0 // indirect; indirect - File system abstraction (Viper dependency)
	github.com/spf13/cast v1.9.2 // indirect; indirect - Type casting utilities (Viper dependency)
	github.com/spf13/pflag v1.0.7 // indirect; indirect - POSIX-style command line flags (Cobra dependency)
	github.com/stretchr/objx v0.5.2 // indirect; indirect - Object manipulation for testing (testify dependency)
	github.com/subosito/gotenv v1.6.0 // indirect; indirect - .env file parser (Viper dependency)
	github.com/xo/terminfo v0.0.0-20220910002029-abceb7e1c41e // indirect; indirect - Terminfo database parser for terminal capabilities
	golang.design/x/clipboard v0.7.1 // indirect - Cross-platform clipboard implementation with image support
	golang.org/x/exp/shiny v0.0.0-20250808145144-a408d31f581a // indirect; indirect - Experimental UI libraries (clipboard dependency)
	golang.org/x/image v0.41.0 // indirect; indirect - Image manipulation (clipboard image support)
	golang.org/x/mobile v0.0.0-20250808145247-395d808d53cd // indirect; indirect - Mobile platform support (clipboard dependency)
	golang.org/x/sync v0.20.0 // indirect; indirect - Synchronization primitives and concurrent patterns
	golang.org/x/sys v0.41.0 // indirect; indirect - Low-level OS interface for system calls
	golang.org/x/text v0.37.0 // indirect; indirect - Text processing, encoding, and Unicode support
	gopkg.in/yaml.v3 v3.0.1 // indirect - YAML parsing and serialization (config and test files)
)

require (
	github.com/adrg/frontmatter v0.2.0
	github.com/adrg/xdg v0.5.3
	github.com/alecthomas/chroma/v2 v2.20.0
	github.com/jellydator/ttlcache/v3 v3.4.0
	github.com/modelcontextprotocol/go-sdk v1.9.1
)

require (
	github.com/BurntSushi/toml v0.3.1 // indirect
	github.com/dlclark/regexp2 v1.11.5 // indirect
	github.com/google/jsonschema-go v0.4.3 // indirect
	github.com/segmentio/asm v1.1.3 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	golang.org/x/oauth2 v0.35.0 // indirect
	golang.org/x/time v0.15.0 // indirect
	gopkg.in/yaml.v2 v2.3.0 // indirect
)
