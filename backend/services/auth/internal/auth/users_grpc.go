package auth

import (
	"context"
	"encoding/json"

	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding"
)

type grpcJSONCodec struct{}

func (grpcJSONCodec) Name() string                    { return "json" }
func (grpcJSONCodec) Marshal(v any) ([]byte, error)   { return json.Marshal(v) }
func (grpcJSONCodec) Unmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }
func init()                                           { encoding.RegisterCodec(grpcJSONCodec{}) }

type grpcUserClient struct{ conn *grpc.ClientConn }

func NewGRPCUserClient(conn *grpc.ClientConn) UserClient { return grpcUserClient{conn: conn} }
func (c grpcUserClient) GetByEmail(ctx context.Context, email string) (User, error) {
	var out User
	err := c.conn.Invoke(ctx, "/user.v1.UserService/GetByEmail", &struct {
		Email string `json:"email"`
	}{email}, &out, grpc.ForceCodec(grpcJSONCodec{}))
	return out, err
}
func (c grpcUserClient) GetByID(ctx context.Context, id string) (User, error) {
	var out User
	err := c.conn.Invoke(ctx, "/user.v1.UserService/GetByID", &struct {
		ID string `json:"id"`
	}{id}, &out, grpc.ForceCodec(grpcJSONCodec{}))
	return out, err
}
