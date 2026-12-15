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
	"time"

	"github.com/libp2p/go-libp2p/core/peer"

	"p2p-chat/internal/chat"
	"p2p-chat/internal/p2p"
)

const (
	logFileName    = "p2p-chat.log"
	maxLogSize     = 10 << 20 // rotate at startup once the file exceeds 10 MiB
	connectTimeout = 10 * time.Second
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "p2p-chat: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	listenPort := flag.Int("port", 9000, "port listen on")
	roomName := flag.String("room", "room-1", "room/topic name to join")
	userName := flag.String("name", "", "username (optional)")
	peerAddr := flag.String("peer", "", "peer multiaddr to connect to at startup (optional)")
	flag.Parse()

	if err := validatePort(*listenPort); err != nil {
		return err
	}

	logFile, err := setupLogging(logFileName)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}
	defer logFile.Close()

	log.Println("starting P2P chat")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	node, err := p2p.NewNode(ctx, *listenPort)
	if err != nil {
		return fmt.Errorf("failed to create p2p node: %w", err)
	}
	defer node.Close()

	displayName := resolveDisplayName(*userName, node.Host.ID().String())

	var uiMutex sync.Mutex

	safePrint := func(format string, a ...interface{}) {
		uiMutex.Lock()
		defer uiMutex.Unlock()
		fmt.Printf(format, a...)
	}

	err = node.PubSub.JoinTopic(ctx, *roomName, func(from peer.ID, msg []byte) {
		chatMsg, err := chat.Parse(msg)
		if err != nil {
			log.Printf("failed to unmarshal message: %v", err)
			return
		}

		safePrint("\n%s\n> ", chatMsg.Display("("+chat.ShortPeerID(from.String())+")"))
	})
	if err != nil {
		return fmt.Errorf("failed to join room: %w", err)
	}

	if *peerAddr != "" {
		info, err := p2p.ParsePeerAddr(*peerAddr)
		if err != nil {
			return fmt.Errorf("invalid -peer address: %w", err)
		}

		connectCtx, connectCancel := context.WithTimeout(ctx, connectTimeout)
		err = node.Connect(connectCtx, info)
		connectCancel()
		if err != nil {
			log.Printf("%v", err)
			safePrint("\n%v\n", err)
		}
	}

	joinMsg := chat.NewSystem(fmt.Sprintf("peer %s joined the room", displayName))
	if err := node.PubSub.Publish(ctx, *roomName, joinMsg); err != nil {
		log.Printf("failed to publish join message: %v", err)
	}

	safePrint("\ntype your message and press Enter to send, /peers to list peers\n> ")

	quit := make(chan struct{})

	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			text := scanner.Text()
			if text == "" {
				safePrint("> ")
				continue
			}

			if text == "/quit" || text == "/exit" {
				close(quit)
				return
			}

			if text == "/peers" {
				peers, err := node.PubSub.TopicPeers(*roomName)
				if err != nil {
					safePrint("failed to list peers: %v\n> ", err)
					continue
				}
				ids := make([]string, len(peers))
				for i, p := range peers {
					ids[i] = p.String()
				}
				safePrint("%s\n> ", chat.PeerList(ids))
				continue
			}

			if peers, err := node.PubSub.TopicPeers(*roomName); err == nil && len(peers) == 0 {
				safePrint("no peers in room yet, message not sent\n> ")
				continue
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

		close(quit)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

	log.Println("p2p-chat is running, press Ctrl+C to stop")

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
	safePrint("bye!\n")
	return nil
}

func validatePort(port int) error {
	if port < 1 || port > 65533 {
		return fmt.Errorf("port must be 1..65533 because port+1 is used for the websocket listener, got %d", port)
	}
	return nil
}

func setupLogging(path string) (*os.File, error) {
	// Rotation happens only at startup: once the file exceeds maxLogSize it
	// is moved aside and a fresh one is opened.
	if info, err := os.Stat(path); err == nil && info.Size() > maxLogSize {
		if err := os.Rename(path, path+".old"); err != nil {
			return nil, err
		}
	}

	logFile, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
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
	return chat.ShortPeerID(peerID)
}
