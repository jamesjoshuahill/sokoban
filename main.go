// Sokoban is a box-pushing puzzle game for the terminal.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/debug"

	tea "charm.land/bubbletea/v2"

	"github.com/jamesjoshuahill/sokoban/internal/levels"
	"github.com/jamesjoshuahill/sokoban/internal/progress"
	"github.com/jamesjoshuahill/sokoban/internal/ui"
)

func main() {
	still := flag.Bool("no-animation", false, "turn off animation")
	version := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "sokoban: unexpected argument %q\n", flag.Arg(0))
		os.Exit(2)
	}
	if *version {
		if info, ok := debug.ReadBuildInfo(); ok {
			fmt.Println("sokoban", info.Main.Version)
		}
		return
	}
	if err := run(!*still); err != nil {
		fmt.Fprintln(os.Stderr, "sokoban:", err)
		os.Exit(1)
	}
}

func run(animate bool) error {
	sets, err := levels.Load()
	if err != nil {
		return err
	}
	options := ui.Options{Animate: animate}
	store, err := openProgress()
	if err != nil {
		options.Notice = err.Error()
	}
	_, err = tea.NewProgram(ui.New(sets, store, options)).Run()
	return err
}

func openProgress() (*progress.Store, error) {
	path, err := progress.DefaultPath()
	if err != nil {
		return progress.InMemory(), fmt.Errorf("progress won't be saved: %w", err)
	}
	return progress.Open(path)
}
