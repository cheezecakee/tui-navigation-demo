# TUI Navigation Demo

This repository contains the source code for my article, **"How TUI Navigation Works on the Inside."**

It demonstrates how to build a minimal terminal UI in Go, covering:

- Reading keyboard input in raw mode
- Rendering a simple menu
- Moving a cursor with `hjkl`
- Redrawing the terminal using ANSI escape sequences

## Running

```bash
go run .
```

Press:

- `h` → move left
- `l` → move right
- `j` → move down
- `k` → move up
- `q` → quit

## Article

Read the full article [here](https://medium.com/@anabel90010/how-tui-navigation-works-on-the-inside-f2369154e02d)
