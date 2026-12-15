package p2p

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	pubsub "github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
)

type PubSubManager struct {
	ps          *pubsub.PubSub
	topics      map[string]*pubsub.Topic
	localPeerID peer.ID
}

func NewPubSubManager(ctx context.Context, h host.Host) (*PubSubManager, error) {
	ps, err := pubsub.NewGossipSub(ctx, h)
	if err != nil {
		return nil, fmt.Errorf("failed to create a PubSub: %w", err)
	}

	return &PubSubManager{
		ps:          ps,
		topics:      make(map[string]*pubsub.Topic),
		localPeerID: h.ID(),
	}, nil
}

// JoinTopic subscribes to topicName and invokes handler for every message
// from other peers; from is the authenticated author of the message.
func (m *PubSubManager) JoinTopic(ctx context.Context, topicName string, handler func(from peer.ID, msg []byte)) error {
	if _, exists := m.topics[topicName]; exists {
		return fmt.Errorf("already joined topic %s", topicName)
	}

	topic, err := m.ps.Join(topicName)
	if err != nil {
		return fmt.Errorf("failed to join topic %s: %w", topicName, err)
	}

	sub, err := topic.Subscribe()
	if err != nil {
		return fmt.Errorf("failed to subscribe to topic %s: %w", topicName, err)
	}

	m.topics[topicName] = topic

	log.Printf("joined topic %s", topicName)

	go m.listenForMessages(ctx, sub, handler)

	return nil
}

func (m *PubSubManager) listenForMessages(ctx context.Context, sub *pubsub.Subscription, handler func(from peer.ID, msg []byte)) {
	for {
		msg, err := sub.Next(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return // context cancelled, exit gracefully
			}
			log.Printf("error receiving message %v", err)
			return
		}

		if msg.ReceivedFrom == m.localPeerID {
			continue
		}

		log.Printf("received message on topic %s from %s: %s",
			*msg.Topic, msg.GetFrom(), string(msg.Data))

		handler(msg.GetFrom(), msg.Data)
	}
}

// TopicPeers returns the peers currently subscribed to topicName.
func (m *PubSubManager) TopicPeers(topicName string) ([]peer.ID, error) {
	topic, exists := m.topics[topicName]
	if !exists {
		return nil, fmt.Errorf("not joined topic %s", topicName)
	}

	return topic.ListPeers(), nil
}

func (m *PubSubManager) Publish(ctx context.Context, topicName string, data interface{}) error {
	topic, exists := m.topics[topicName]
	if !exists {
		return fmt.Errorf("not joined topic %s", topicName)
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	if err := topic.Publish(ctx, jsonData); err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	return nil
}
