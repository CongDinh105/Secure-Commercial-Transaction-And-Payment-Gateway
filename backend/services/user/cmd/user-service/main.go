package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/encoding"
	"google.golang.org/grpc/status"

	"nopaynogain/backend/services/user/internal/user"
)

func main() {
	pool, err := pgxpool.New(context.Background(), databaseURL())
	if err != nil {
		log.Fatalf("configure database connection: %v", err)
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("connect to database: %v", err)
	}

	server := &http.Server{
		Addr:    ":8080",
		Handler: user.NewHandler(user.NewPostgresRepository(pool)),
	}
	grpcListener, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalf("listen for gRPC: %v", err)
	}
	grpcServer := grpc.NewServer()
	grpcServer.RegisterService(&userGRPCServiceDesc, &userGRPCServer{repository: user.NewPostgresRepository(pool)})
	go func() {
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Printf("gRPC server stopped: %v", err)
		}
	}()
	log.Printf("user service listening on %s", server.Addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

type jsonCodec struct{}

func init()                                          { encoding.RegisterCodec(jsonCodec{}) }
func (jsonCodec) Name() string                       { return "json" }
func (jsonCodec) Marshal(v any) ([]byte, error)      { return json.Marshal(v) }
func (jsonCodec) Unmarshal(data []byte, v any) error { return json.Unmarshal(data, v) }

type userLookupRequest struct {
	Email string `json:"email"`
}
type userIDRequest struct {
	ID string `json:"id"`
}
type userLookupResponse struct {
	ID             string `json:"id"`
	Email          string `json:"email"`
	Role           string `json:"role"`
	HashedPassword string `json:"hashed_password"`
}
type userGRPCServer struct{ repository user.Repository }

func (s *userGRPCServer) GetByEmail(ctx context.Context, req *userLookupRequest) (*userLookupResponse, error) {
	u, err := s.repository.GetByEmail(ctx, req.Email)
	return s.response(u, err)
}
func (s *userGRPCServer) GetByID(ctx context.Context, req *userIDRequest) (*userLookupResponse, error) {
	u, err := s.repository.GetByID(ctx, req.ID)
	return s.response(u, err)
}
func (s *userGRPCServer) response(u user.AuthUser, err error) (*userLookupResponse, error) {
	if errors.Is(err, user.ErrUserNotFound) {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "user lookup failed")
	}
	return &userLookupResponse{ID: u.ID, Email: u.Email, Role: u.Role, HashedPassword: u.HashedPassword}, nil
}

var userGRPCServiceDesc = grpc.ServiceDesc{ServiceName: "user.v1.UserService", HandlerType: (*interface{})(nil), Methods: []grpc.MethodDesc{{MethodName: "GetByEmail", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(userLookupRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	impl := srv.(*userGRPCServer)
	if interceptor == nil {
		return impl.GetByEmail(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/user.v1.UserService/GetByEmail"}
	return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) { return impl.GetByEmail(ctx, req.(*userLookupRequest)) })
}}, {MethodName: "GetByID", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := new(userIDRequest)
	if err := dec(req); err != nil {
		return nil, err
	}
	impl := srv.(*userGRPCServer)
	if interceptor == nil {
		return impl.GetByID(ctx, req)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/user.v1.UserService/GetByID"}
	return interceptor(ctx, req, info, func(ctx context.Context, r any) (any, error) { return impl.GetByID(ctx, r.(*userIDRequest)) })
}}}}

func databaseURL() string {
	for _, key := range []string{"USER_DB_DB", "USER_DB_USER", "USER_DB_PASSWORD"} {
		if os.Getenv(key) == "" {
			log.Fatalf("required environment variable %s is not set", key)
		}
	}
	host := valueOrDefault("DB_HOST", "localhost")
	port := valueOrDefault("DB_PORT", "5432")
	connection := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(os.Getenv("USER_DB_USER"), os.Getenv("USER_DB_PASSWORD")),
		Host:   fmt.Sprintf("%s:%s", host, port),
		Path:   "/" + os.Getenv("USER_DB_DB"),
	}
	return connection.String()
}

func valueOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
