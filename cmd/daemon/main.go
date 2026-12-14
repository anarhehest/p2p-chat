package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"p2p-chat/internal/chat"
	"p2p-chat/internal/p2p"
)

func main() {
	listenPort := flag.Int("port", 9000, "port listen on")
	roomName := flag.String("room", "room-1", "room/topic name to join")
	userName := flag.String("name", "", "username (optional)")
	flag.Parse()

	log.Println("starting P2P chat")

	logFile, err := setupLogging()
	if err != nil {
		fmt.Printf("failed to open log file: %v", err)
		os.Exit(1)
	}
	defer logFile.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	node, err := p2p.NewNode(ctx, *listenPort)
	if err != nil {
		fmt.Printf("failed to create p2p node: %v", err)
		log.Fatalf("failed to create p2p node: %v", err)
	}
	defer node.Close()

	displayName := resolveDisplayName(*userName, node.Host.ID().String())

	var uiMutex sync.Mutex

	safePrint := func(format string, a ...interface{}) {
		uiMutex.Lock()
		defer uiMutex.Unlock()
		fmt.Printf(format, a...)
	}

	err = node.PubSub.JoinTopic(ctx, *roomName, func(msg []byte) {
		chatMsg, err := chat.Parse(msg)
		if err != nil {
			log.Printf("failed to unmarshal message: %v", err)
			return
		}

		safePrint("\n%s\n> ", chatMsg)
	})
	if err != nil {
		log.Fatalf("failed to join room: %v", err)
	}

	joinMsg := chat.NewSystem(fmt.Sprintf("peer %s joined the room", displayName))
	if err := node.PubSub.Publish(ctx, *roomName, joinMsg); err != nil {
		log.Printf("failed to publish join message: %v", err)
	}

	safePrint("\ntype your message and press Enter to send\n> ")

	quit := make(chan struct{})

	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			text := scanner.Text()
			if text == "" {
				fmt.Print("> ")
				continue
			}

			if text == "/quit" || text == "/exit" {
				close(quit)
				return
			}

			chatMsg := chat.NewText(displayName, text)

			if err := node.PubSub.Publish(ctx, *roomName, chatMsg); err != nil {
				safePrint("failed to send message: %v", err)
				continue
			}

			safePrint("%s\n> ", chatMsg.Display(" (you)"))
		}

		if err := scanner.Err(); err != nil {
			log.Printf("error reading stdin: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

	log.Println("daemon is running, press Ctrl+C to stop")

	select {
	case <-sigCh:
		log.Println("shutting down gracefully")
	case <-quit:
		log.Println("quitting from stdin")
	}

	// Publishing is asynchronous inside gossipsub: the leave notice is
	// best-effort and may be lost if the process exits right after this call.
	leaveMsg := chat.NewSystem(fmt.Sprintf("peer %s left the room", displayName))
	if err := node.PubSub.Publish(ctx, *roomName, leaveMsg); err != nil {
		log.Printf("failed to publish leave message: %v", err)
	}

	cancel()
	fmt.Println("bye!")
}

func setupLogging() (*os.File, error) {
	logFile, err := os.OpenFile("daemon.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	log.SetOutput(logFile)
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	return logFile, nil
}

func resolveDisplayName(userName, peerID string) string {
	if userName != "" {
		return userName
	}
	return peerID[len(peerID)-6:]
}
