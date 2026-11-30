package product

import (
	"context"
	"encoding/json"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/encoding"
	"google.golang.org/grpc/status"
)

type stockRequest struct {
	ProductID string `json:"product_id"`
	Delta     int32  `json:"delta"`
}
type productRequest struct {
	ProductID string `json:"product_id"`
}
type grpcJSONCodec struct{}

func (grpcJSONCodec) Name() string                    { return "json" }
func (grpcJSONCodec) Marshal(v any) ([]byte, error)   { return json.Marshal(v) }
func (grpcJSONCodec) Unmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }
func init()                                           { encoding.RegisterCodec(grpcJSONCodec{}) }

type stockServer struct{ repo Repository }

func RegisterGRPC(server *grpc.Server, repo Repository) {
	server.RegisterService(&stockServiceDesc, &stockServer{repo: repo})
}
func (s *stockServer) AdjustStock(ctx context.Context, in *stockRequest) (*struct{}, error) {
	err := s.repo.AdjustStock(ctx, in.ProductID, in.Delta)
	switch {
	case errors.Is(err, ErrNotFound):
		return nil, status.Error(codes.NotFound, "product not found")
	case errors.Is(err, ErrInsufficientStock):
		return nil, status.Error(codes.FailedPrecondition, "insufficient stock")
	case err != nil:
		return nil, status.Error(codes.Internal, "stock update failed")
	}
	return &struct{}{}, nil
}
func (s *stockServer) GetProduct(ctx context.Context, in *productRequest) (*Product, error) {
	p, err := s.repo.GetByID(ctx, in.ProductID)
	if errors.Is(err, ErrNotFound) {
		return nil, status.Error(codes.NotFound, "product not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "product lookup failed")
	}
	return &p, nil
}

var stockServiceDesc = grpc.ServiceDesc{ServiceName: "product.v1.ProductService", HandlerType: (*interface{})(nil), Methods: []grpc.MethodDesc{
	{MethodName: "AdjustStock", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
		in := new(stockRequest)
		if err := dec(in); err != nil {
			return nil, err
		}
		call := func(ctx context.Context, req any) (any, error) {
			return srv.(*stockServer).AdjustStock(ctx, req.(*stockRequest))
		}
		if interceptor == nil {
			return call(ctx, in)
		}
		return interceptor(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/product.v1.ProductService/AdjustStock"}, call)
	}},
	{MethodName: "GetProduct", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
		in := new(productRequest)
		if err := dec(in); err != nil {
			return nil, err
		}
		call := func(ctx context.Context, req any) (any, error) {
			return srv.(*stockServer).GetProduct(ctx, req.(*productRequest))
		}
		if interceptor == nil {
			return call(ctx, in)
		}
		return interceptor(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/product.v1.ProductService/GetProduct"}, call)
	}},
}}
