package p2p

import (
	"context"
	"fmt"
	"io"
	"log"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/discovery/mdns"
	"github.com/multiformats/go-multiaddr"
)

type Node struct {
	Host   host.Host
	PubSub *PubSubManager
	mdns   io.Closer
}

type discoveryNotifee struct {
	node *Node
}

func (dn *discoveryNotifee) HandlePeerFound(pi peer.AddrInfo) {
	log.Printf("mDNS discover peer: %s", pi.ID)

	ctx := context.Background()
	if err := dn.node.Host.Connect(ctx, pi); err != nil {
		log.Printf("failed to connect to discovered peer %s: %v", pi.ID, err)
	} else {
		log.Printf("connected to discovered peer %s", pi.ID)
	}
}

func NewNode(ctx context.Context, listenPort int) (*Node, error) {
	// libp2p.Identity is not passed on purpose: the key pair and peer ID are
	// generated fresh on every launch and are not persisted.
	host, err := libp2p.New(
		libp2p.ListenAddrStrings(
			fmt.Sprintf("/ip4/0.0.0.0/tcp/%d", listenPort),
			fmt.Sprintf("/ip4/0.0.0.0/tcp/%d/ws", listenPort+1),
		),
		libp2p.NATPortMap(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed creating libp2p host: %w", err)
	}

	psm, err := NewPubSubManager(ctx, host)
	if err != nil {
		_ = host.Close()
		return nil, fmt.Errorf("failed to create PubSub manager: %w", err)
	}

	node := &Node{
		Host:   host,
		PubSub: psm,
	}

	notifee := &discoveryNotifee{node: node}
	service := mdns.NewMdnsService(host, "p2p-chat", notifee)
	if err := service.Start(); err != nil {
		_ = host.Close()
		return nil, fmt.Errorf("failed to start mDNS service: %w", err)
	}
	node.mdns = service

	log.Printf("peer id: %s", node.Host.ID())
	log.Printf("listening on:")
	for _, addr := range node.Host.Addrs() {
		log.Printf("%s/p2p/%s", addr, node.Host.ID())
	}

	return node, nil
}

func (n *Node) Close() error {
	log.Println("closing p2p node")
	if err := n.mdns.Close(); err != nil {
		log.Printf("failed to close mDNS service: %v", err)
	}
	return n.Host.Close()
}

// Connect dials a peer and waits until the connection is established or ctx expires.
func (n *Node) Connect(ctx context.Context, info *peer.AddrInfo) error {
	log.Printf("connecting to peer %s", info.ID)
	if err := n.Host.Connect(ctx, *info); err != nil {
		return fmt.Errorf("failed to connect to peer %s: %w", info.ID, err)
	}

	log.Printf("connected to peer %s", info.ID)
	return nil
}

// ParsePeerAddr parses a multiaddr containing a /p2p/<peer-id> component.
func ParsePeerAddr(addr string) (*peer.AddrInfo, error) {
	maddr, err := multiaddr.NewMultiaddr(addr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse multiaddr: %w", err)
	}

	info, err := peer.AddrInfoFromP2pAddr(maddr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse peer address: %w", err)
	}

	return info, nil
}
