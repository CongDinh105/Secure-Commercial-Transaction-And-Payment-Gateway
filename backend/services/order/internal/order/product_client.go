package order

import (
	"context"
	"encoding/json"

	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding"
)

type Product struct {
	ID          string `json:"id"`
	ProductName string `json:"product_name"`
	Currency    string `json:"currency"`
	Price       int64  `json:"price"`
}
type ProductClient interface {
	GetProduct(context.Context, string) (Product, error)
	AdjustStock(context.Context, string, int32) error
}
type grpcJSONCodec struct{}

func (grpcJSONCodec) Name() string                    { return "json" }
func (grpcJSONCodec) Marshal(v any) ([]byte, error)   { return json.Marshal(v) }
func (grpcJSONCodec) Unmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }
func init()                                           { encoding.RegisterCodec(grpcJSONCodec{}) }

type GRPCProductClient struct{ conn *grpc.ClientConn }

func NewGRPCProductClient(conn *grpc.ClientConn) ProductClient { return &GRPCProductClient{conn: conn} }
func (c *GRPCProductClient) GetProduct(ctx context.Context, id string) (Product, error) {
	var out Product
	err := c.conn.Invoke(ctx, "/product.v1.ProductService/GetProduct", struct {
		ProductID string `json:"product_id"`
	}{id}, &out, grpc.ForceCodec(grpcJSONCodec{}))
	return out, err
}
func (c *GRPCProductClient) AdjustStock(ctx context.Context, id string, delta int32) error {
	return c.conn.Invoke(ctx, "/product.v1.ProductService/AdjustStock", struct {
		ProductID string `json:"product_id"`
		Delta     int32  `json:"delta"`
	}{id, delta}, &struct{}{}, grpc.ForceCodec(grpcJSONCodec{}))
}
