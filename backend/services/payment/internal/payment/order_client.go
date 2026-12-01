package payment

import (
	"context"
	"encoding/json"

	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding"
)

type orderInfo struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Status   string `json:"status"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type orderClient struct{ conn *grpc.ClientConn }
type jsonCodec struct{}

func (jsonCodec) Name() string                    { return "json" }
func (jsonCodec) Marshal(v any) ([]byte, error)   { return json.Marshal(v) }
func (jsonCodec) Unmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }

func init() { encoding.RegisterCodec(jsonCodec{}) }

func (c orderClient) get(ctx context.Context, id string) (orderInfo, error) {
	var out orderInfo
	err := c.conn.Invoke(ctx, "/order.v1.OrderPaymentService/GetPaymentOrder", struct {
		OrderID string `json:"order_id"`
	}{id}, &out, grpc.ForceCodec(jsonCodec{}))
	return out, err
}

func (c orderClient) paid(ctx context.Context, id string) error {
	return c.conn.Invoke(ctx, "/order.v1.OrderPaymentService/SetPaymentStatus", struct {
		OrderID string `json:"order_id"`
		Status  string `json:"status"`
	}{id, "paid"}, &struct{}{}, grpc.ForceCodec(jsonCodec{}))
}
