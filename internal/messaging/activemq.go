package messaging

import (
	"Skilltest_erajaya/internal/config"
	"Skilltest_erajaya/internal/logger"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-stomp/stomp/v3"
)

type ActiveMQClient struct {
	cfg   *config.Config
	conn  *stomp.Conn
	queue string
}

type PurchaseMessage struct {
	SKU     string `json:"sku"`
	Qty     int    `json:"qty"`
	TraceID string `json:"trace_id,omitempty"`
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
func (c *ActiveMQClient) PublishPurchase(ctx context.Context, sku string, qty int) error {
	traceID := ""
	if tid, ok := ctx.Value(logger.TraceIDKey).(string); ok {
		traceID = tid
	}

	msg := PurchaseMessage{
		SKU:     sku,
		Qty:     qty,
		TraceID: traceID,
	}

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal purchase message: %w", err)
	}

	err = c.conn.Send(c.queue, "application/json", body)
	if err != nil {
		return fmt.Errorf("failed to send message to ActiveMQ: %w", err)
	}

	slog.InfoContext(ctx, "[ActiveMQ] Published purchase message", slog.String("sku", sku), slog.Int("qty", qty))
	return nil
}

// StartConsumer starts consuming purchase messages in a background goroutine
func (c *ActiveMQClient) StartConsumer(ctx context.Context, processFunc func(ctx context.Context, sku string, qty int) error) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				slog.InfoContext(ctx, "[ActiveMQ] Subscribing to queue", slog.String("queue", c.queue))
				sub, err := c.conn.Subscribe(c.queue, stomp.AckClient)
				if err != nil {
					slog.ErrorContext(ctx, "[ActiveMQ] Subscription failed. Retrying in 5s...", slog.Any("error", err))
					time.Sleep(5 * time.Second)

					// Attempt to reconnect if connection lost
					newConn, err := config.NewActiveMQ(c.cfg)
					if err == nil {
						c.conn = newConn
					}
					continue
				}

				slog.InfoContext(ctx, "[ActiveMQ] Consumer started successfully")
				for {
					msg, err := sub.Read()
					if err != nil {
						slog.ErrorContext(ctx, "[ActiveMQ] Error reading message. Reconnecting...", slog.Any("error", err))
						break
					}

					var pm PurchaseMessage
					if err := json.Unmarshal(msg.Body, &pm); err != nil {
						slog.ErrorContext(ctx, "[ActiveMQ] Error unmarshaling message", slog.Any("error", err), slog.String("body", string(msg.Body)))
						// Ack to discard malformed messages
						_ = c.conn.Ack(msg)
						continue
					}

					// Create message context with trace ID
					msgCtx := context.Background()
					if pm.TraceID != "" {
						msgCtx = context.WithValue(msgCtx, logger.TraceIDKey, pm.TraceID)
					}

					slog.InfoContext(msgCtx, "[ActiveMQ] Received purchase message", slog.String("sku", pm.SKU), slog.Int("qty", pm.Qty))
					if err := processFunc(msgCtx, pm.SKU, pm.Qty); err != nil {
						slog.ErrorContext(msgCtx, "[ActiveMQ] Process function failed", slog.Any("error", err))
					}

					if err := c.conn.Ack(msg); err != nil {
						slog.ErrorContext(msgCtx, "[ActiveMQ] Failed to ACK message", slog.Any("error", err))
					}
				}
				sub.Unsubscribe()
				time.Sleep(2 * time.Second)
			}
		}
	}()
}
