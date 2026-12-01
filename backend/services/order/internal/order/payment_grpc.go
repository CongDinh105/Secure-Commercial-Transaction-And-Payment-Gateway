package order

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/encoding"
	"google.golang.org/grpc/status"
)

type paymentOrderRequest struct {
	OrderID string `json:"order_id"`
}
type paymentOrder struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	Status   string `json:"status"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}
type orderStatusRequest struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
}
type orderJSONCodec struct{}

func (orderJSONCodec) Name() string                    { return "json" }
func (orderJSONCodec) Marshal(v any) ([]byte, error)   { return json.Marshal(v) }
func (orderJSONCodec) Unmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }
func init()                                            { encoding.RegisterCodec(orderJSONCodec{}) }

type paymentGRPCServer struct{ pool *pgxpool.Pool }

func RegisterGRPC(s *grpc.Server, pool *pgxpool.Pool) {
	s.RegisterService(&paymentOrderServiceDesc, &paymentGRPCServer{pool: pool})
}
func (s *paymentGRPCServer) GetPaymentOrder(ctx context.Context, in *paymentOrderRequest) (*paymentOrder, error) {
	var out paymentOrder
	err := s.pool.QueryRow(ctx, `SELECT id::text,user_id::text,status,total_amount,currency FROM orders WHERE id=$1`, in.OrderID).Scan(&out.ID, &out.UserID, &out.Status, &out.Amount, &out.Currency)
	if err != nil {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	return &out, nil
}
func (s *paymentGRPCServer) SetPaymentStatus(ctx context.Context, in *orderStatusRequest) (*struct{}, error) {
	if in.Status != "paid" {
		return nil, status.Error(codes.InvalidArgument, "invalid payment status")
	}
	tag, err := s.pool.Exec(ctx, `UPDATE orders SET status='paid',updated_at=now() WHERE id=$1 AND status IN ('pending','paid')`, in.OrderID)
	if err != nil {
		return nil, status.Error(codes.Internal, "order update failed")
	}
	if tag.RowsAffected() == 0 {
		return nil, status.Error(codes.FailedPrecondition, "order cannot be paid")
	}
	return &struct{}{}, nil
}

var paymentOrderServiceDesc = grpc.ServiceDesc{ServiceName: "order.v1.OrderPaymentService", HandlerType: (*interface{})(nil), Methods: []grpc.MethodDesc{
	{MethodName: "GetPaymentOrder", Handler: func(srv any, ctx context.Context, dec func(any) error, i grpc.UnaryServerInterceptor) (any, error) {
		in := new(paymentOrderRequest)
		if err := dec(in); err != nil {
			return nil, err
		}
		call := func(ctx context.Context, req any) (any, error) {
			return srv.(*paymentGRPCServer).GetPaymentOrder(ctx, req.(*paymentOrderRequest))
		}
		if i == nil {
			return call(ctx, in)
		}
		return i(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/order.v1.OrderPaymentService/GetPaymentOrder"}, call)
	}},
	{MethodName: "SetPaymentStatus", Handler: func(srv any, ctx context.Context, dec func(any) error, i grpc.UnaryServerInterceptor) (any, error) {
		in := new(orderStatusRequest)
		if err := dec(in); err != nil {
			return nil, err
		}
		call := func(ctx context.Context, req any) (any, error) {
			return srv.(*paymentGRPCServer).SetPaymentStatus(ctx, req.(*orderStatusRequest))
		}
		if i == nil {
			return call(ctx, in)
		}
		return i(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/order.v1.OrderPaymentService/SetPaymentStatus"}, call)
	}},
}}
