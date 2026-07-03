package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"Skilltest_erajaya/internal/config"

	"github.com/go-stomp/stomp/v3"
)

type ActiveMQClient struct {
	cfg   *config.Config
	conn  *stomp.Conn
	queue string
}

type PurchaseMessage struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}

func NewActiveMQClient(cfg *config.Config) (*ActiveMQClient, error) {
	conn, err := config.NewActiveMQ(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ActiveMQ: %w", err)
	}

	return &ActiveMQClient{
		cfg:   cfg,
		conn:  conn,
		queue: cfg.ActiveMQQueue,
	}, nil
}

func (c *ActiveMQClient) Close() {
	if c.conn != nil {
		c.conn.Disconnect()
	}
}

// PublishPurchase sends a purchase message to ActiveMQ
func (c *ActiveMQClient) PublishPurchase(sku string, qty int) error {
	msg := PurchaseMessage{
		SKU: sku,
		Qty: qty,
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal purchase message: %w", err)
	}

	err = c.conn.Send(c.queue, "application/json", body)
	if err != nil {
		return fmt.Errorf("failed to send message to ActiveMQ: %w", err)
	}

	log.Printf("[ActiveMQ] Published purchase message: SKU=%s, Qty=%d", sku, qty)
	return nil
}

// StartConsumer starts consuming purchase messages in a background goroutine
func (c *ActiveMQClient) StartConsumer(ctx context.Context, processFunc func(sku string, qty int) error) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				log.Printf("[ActiveMQ] Subscribing to queue: %s", c.queue)
				sub, err := c.conn.Subscribe(c.queue, stomp.AckClient)
				if err != nil {
					log.Printf("[ActiveMQ] Subscription failed: %v. Retrying in 5s...", err)
					time.Sleep(5 * time.Second)

					// Attempt to reconnect if connection lost
					newConn, err := config.NewActiveMQ(c.cfg)
					if err == nil {
						c.conn = newConn
					}
					continue
				}

				log.Printf("[ActiveMQ] Consumer started successfully")
				for {
					msg, err := sub.Read()
					if err != nil {
						log.Printf("[ActiveMQ] Error reading message: %v. Reconnecting...", err)
						break
					}

					var pm PurchaseMessage
					if err := json.Unmarshal(msg.Body, &pm); err != nil {
						log.Printf("[ActiveMQ] Error unmarshaling message: %v. Message body: %s", err, string(msg.Body))
						// Ack to discard malformed messages
						_ = c.conn.Ack(msg)
						continue
					}

					log.Printf("[ActiveMQ] Received purchase message: SKU=%s, Qty=%d", pm.SKU, pm.Qty)
					if err := processFunc(pm.SKU, pm.Qty); err != nil {
						log.Printf("[ActiveMQ] Process function failed: %v", err)
					}

					if err := c.conn.Ack(msg); err != nil {
						log.Printf("[ActiveMQ] Failed to ACK message: %v", err)
					}
				}
				sub.Unsubscribe()
				time.Sleep(2 * time.Second)
			}
		}
	}()
}
