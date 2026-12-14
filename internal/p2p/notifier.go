package p2p

import (
	"log"

	"github.com/libp2p/go-libp2p/core/network"
	"github.com/multiformats/go-multiaddr"
)

type ConnNotifiee struct{}

func (cn *ConnNotifiee) Listen(net network.Network, addr multiaddr.Multiaddr) {
	log.Printf("listening on %s", addr)
}

func (cn *ConnNotifiee) ListenClose(net network.Network, addr multiaddr.Multiaddr) {
	log.Printf("stopped listening on %s", addr)
}

func (cn *ConnNotifiee) Connected(net network.Network, conn network.Conn) {
	remotePeer := conn.RemotePeer()
	remoteAddr := conn.RemoteMultiaddr()
	log.Printf("connected to peer %s at %s", remotePeer, remoteAddr)
}

func (cn *ConnNotifiee) Disconnected(net network.Network, conn network.Conn) {
	remotePeer := conn.RemotePeer()
	log.Printf("disconnected from peer %s", remotePeer)
}

func (cn *ConnNotifiee) OpenedStream(net network.Network, stream network.Stream) {
	remotePeer := stream.Conn().RemotePeer()
	protocol := stream.Protocol()
	log.Printf("opened stream to %s with protocol %s", remotePeer, protocol)
}

func (cn *ConnNotifiee) ClosedStream(net network.Network, stream network.Stream) {
	remotePeer := stream.Conn().RemotePeer()
	log.Printf("closed stream to %s", remotePeer)
}

var _ network.Notifiee = (*ConnNotifiee)(nil)
