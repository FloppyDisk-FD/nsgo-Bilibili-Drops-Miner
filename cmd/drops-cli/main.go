// Command drops-cli is the headless CLI companion for Bilibili Drops Miner.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/config"
	"github.com/FloppyDisk-FD/nsgo-Bilibili-Drops-Miner/internal/miner"
)

const (
	ansiReset = "\x1b[0m"
	ansiCyan  = "\x1b[36m"
	ansiGreen = "\x1b[32m"
	ansiRed   = "\x1b[31m"
	ansiYell  = "\x1b[33m"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("drops-cli", flag.ContinueOnError)
	cookieFlag := fs.String("cookie", "", "Bilibili cookie string")
	roomsFlag := fs.String("rooms", "", "Room IDs, comma or newline separated")
	threadsFlag := fs.Int("threads", 1, fmt.Sprintf("Sessions per room (1-%d)", config.MaxThreadCount))
	reconnectFlag := fs.Int("reconnect-delay", 8, "Reconnect delay in seconds")
	taskIDsFlag := fs.String("task-ids", "", "Task IDs for progress monitoring (comma separated)")
	taskIntervalFlag := fs.Int("task-interval", 30, "Task query interval in seconds")
	notifyURLsFlag := fs.String("notify-urls", "", "Notification URLs (Gotify, ServerChan, WeCom)")
	disableNotify := fs.Bool("disable-task-notify", false, "Disable notification when task completes")
	noColor := fs.Bool("no-color", false, "Disable ANSI colored logs")
	verbose := fs.Bool("v", false, "Enable debug logs")
	fs.BoolVar(verbose, "verbose", false, "Enable debug logs")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	reader := bufio.NewReader(os.Stdin)
	cookie := strings.TrimSpace(*cookieFlag)
	if cookie == "" {
		fmt.Println("Please input Bilibili cookie:")
		fmt.Print("> ")
		line, _ := reader.ReadString('\n')
		cookie = strings.TrimSpace(line)
	}

	roomsRaw := strings.TrimSpace(*roomsFlag)
	if roomsRaw == "" {
		fmt.Println("Please input room ids (comma separated):")
		fmt.Print("> ")
		line, _ := reader.ReadString('\n')
		roomsRaw = strings.TrimSpace(line)
	}

	roomIDs, err := config.ParseRoomIDs(roomsRaw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Run failed: %v\n", err)
		return 1
	}

	cfg := config.MinerConfig{
		Cookie:                   cookie,
		RoomIDs:                  roomIDs,
		ThreadCount:              *threadsFlag,
		ReconnectDelaySeconds:    *reconnectFlag,
		TaskIDs:                  config.ParseTaskIDs(*taskIDsFlag),
		TaskQueryIntervalSeconds: *taskIntervalFlag,
		NotifyURLs:               config.ParseNotifyURLs(*notifyURLsFlag),
		NotifyOnTaskComplete:     !*disableNotify,
	}
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Run failed: %v\n", err)
		return 1
	}

	useColor := !*noColor && os.Getenv("NO_COLOR") == "" && isTerminal(os.Stdout)

	m := miner.New(cfg, miner.Options{
		OnLog: func(entry miner.LogEntry) {
			line := entry.Format(*verbose)
			if useColor {
				fmt.Printf("%s%s%s\n", levelColor(entry.Level), line, ansiReset)
			} else {
				fmt.Println(line)
			}
		},
	})
	m.SetVerbose(*verbose)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := m.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Run failed: %v\n", err)
		return 1
	}
	return 0
}

func levelColor(l miner.LogLevel) string {
	switch l {
	case miner.LogDebug:
		return ansiCyan
	case miner.LogWarn:
		return ansiYell
	case miner.LogError:
		return ansiRed
	default:
		return ansiGreen
	}
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}
