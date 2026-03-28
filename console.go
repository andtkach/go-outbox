package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"runtime"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/term"
)

// openConsole opens a direct handle to the terminal, bypassing any stdin
// redirection. This is required on Windows when running inside an IDE or
// shell that pipes stdin, which makes os.Stdin an invalid console handle.
func openConsole() (*os.File, error) {
	if runtime.GOOS == "windows" {
		return os.OpenFile("CONIN$", os.O_RDWR, 0)
	}
	return os.OpenFile("/dev/tty", os.O_RDWR, 0)
}

// readInput reads single keypresses in raw mode.
// Closes quit when 'q' is pressed; creates a new order on 'n'.
func readInput(ctx context.Context, pool *pgxpool.Pool, notify chan<- struct{}, quit chan<- struct{}) {
	con, err := openConsole()
	if err != nil {
		log.Printf("[main] Failed to open console: %v", err)
		return
	}
	defer func(con *os.File) {
		err := con.Close()
		if err != nil {
			log.Printf("[main] Failed to close console: %v", err)
		}
	}(con)

	fd := int(con.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		log.Printf("[main] Failed to set terminal raw mode: %v", err)
		return
	}
	defer func(fd int, oldState *term.State) {
		err := term.Restore(fd, oldState)
		if err != nil {
			log.Printf("[main] Failed to restore terminal state: %v", err)
		}
	}(fd, oldState)

	fmt.Println("[main] Press 'n' to create a new order, 'q' to quit.")

	buf := make([]byte, 1)
	for {
		if _, err := con.Read(buf); err != nil {
			return
		}
		switch buf[0] {
		case 'q', 'Q':
			fmt.Println("[main] Quitting")
			close(quit)
			return
		case 'n', 'N':
			fmt.Println("[main] Create new order")
			go createNewOrder(ctx, pool, notify)
		}
	}
}
