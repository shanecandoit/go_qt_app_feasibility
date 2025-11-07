# go_qt_sheets

A small Go + Qt example project: a basic MDI (multiple document interface) spreadsheet-style app built with the therecipe/qt Go bindings.

This repository demonstrates how to create a simple Qt GUI from Go and how the therecipe/qt bindings integrate with a helper runtime (qtbox).

Why this project exists
- Learn and prototype Qt desktop UIs using Go.
- Provide a minimal starting point for building spreadsheet-like apps with Qt widgets (QMdiArea, QMainWindow, menus).

Contents
- `main.go` — example app that creates a main window, a dock with recent sheets, and simple MDI sub-windows.
- `tmp_qt_repo/` — generated therecipe/qt bindings used by the project (auto-generated code).

Prerequisites (Windows-focused)
- Go 1.20+ (or your installed version that the project targets).
- A C++ toolchain and Qt if you plan to re-run `qtsetup` or build native bindings yourself (MSYS2/MinGW-w64 or MSVC + matching Qt build).

Quick start (run the demo)
1. Build the executable:

```bash
cd /d/code/go/go_qt_sheets
go build
```

2. Run the executable:

```bash
./go_qt_sheets.exe
```

Note: On first run the therecipe/qt bindings will try to find/launch a small helper runtime called `qtbox` (see below). If qtbox is not present the bindings may attempt to download it automatically.

About qtbox
- `qtbox` is a small helper process used to host the Qt runtime and provide an IPC bridge between the generated Go bindings and the Qt event loop. The therecipe/qt generated code will attempt to locate `qtbox.exe` in a few places (repo root, temp build folder, or a `qtbox` subfolder). If not found, it may attempt to download a prebuilt `qtbox` release from GitHub.
- If the helper cannot be started or downloaded (network/firewall/permissions), the application will fail at startup with interop errors.

Resolving qtbox issues (recommended approaches)
- Easiest (offline): download the correct `qtbox` release for your OS/arch from https://github.com/therecipe/box/releases and place `qtbox.exe` in the repository root (or `qtbox/qtbox.exe`). Then run the executable again.
- Allow downloader: ensure your machine allows outbound HTTPS and your AV/firewall permits the process to spawn and connect on localhost. Rerun the program — the helper may download and start automatically.
- Full local setup (recommended for development): install Qt + a C++ toolchain and run `qtsetup` from `github.com/therecipe/qt/cmd/qtsetup` to configure bindings and local runtimes. This avoids reliance on the remote prebuilt qtbox.

Troubleshooting
- Error: "failed to download qtbox" or socket connect errors — typically a firewall/AV policy or blocked outbound network. Try placing `qtbox.exe` locally or allowing the download.
- Error: "interface conversion: interface {} is nil, not *core.QCoreApplication" — indicates qtbox/interop server didn't start or the process couldn't connect.

Proof of Concept

This project is just a proof of concept for a go project to check the feasability and performance of a go/qt ui. Not super in love with it.

License

AGPL
