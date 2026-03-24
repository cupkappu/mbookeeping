package grpchandler

import (
	"context"
	"errors"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mbookeeping/pkg/security"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	defaultJWTIssuer   = "identity_service"
	defaultJWTAudience = "accounting_services"
)

type grpcClaims struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

type jwtAuthenticator struct {
	secret []byte
}

func newJWTAuthenticator(secret string) *jwtAuthenticator {
	return &jwtAuthenticator{secret: []byte(secret)}
}

func UnaryAuthInterceptor(secret string) grpc.UnaryServerInterceptor {
	authenticator := newJWTAuthenticator(secret)
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		newCtx, err := authenticator.authenticate(ctx)
		if err != nil {
			return nil, err
		}
		return handler(newCtx, req)
	}
}

func StreamAuthInterceptor(secret string) grpc.StreamServerInterceptor {
	authenticator := newJWTAuthenticator(secret)
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		newCtx, err := authenticator.authenticate(ss.Context())
		if err != nil {
			return err
		}

		return handler(srv, &wrappedStream{
			ServerStream: ss,
			ctx:          newCtx,
		})
	}
}

func (a *jwtAuthenticator) authenticate(ctx context.Context) (context.Context, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "metadata is not provided")
	}

	values := md.Get("authorization")
	if len(values) == 0 {
		return nil, status.Error(codes.Unauthenticated, "authorization token is not provided")
	}

	authHeader := values[0]
	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		return nil, status.Error(codes.Unauthenticated, "invalid authorization header format")
	}

	token := strings.TrimPrefix(authHeader, prefix)
	claims, err := a.validateToken(token)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	newCtx := security.WithTenantID(ctx, claims.TenantID)
	newCtx = security.WithUserID(newCtx, claims.UserID)
	return context.WithValue(newCtx, "auth_token", token), nil
}

func (a *jwtAuthenticator) validateToken(tokenString string) (*grpcClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &grpcClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return a.secret, nil
	}, jwt.WithAudience(defaultJWTAudience), jwt.WithIssuer(defaultJWTIssuer))
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, errors.New("token has expired")
		}
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(*grpcClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}
	if claims.UserID == "" || claims.TenantID == "" {
		return nil, errors.New("invalid token claims")
	}

	return claims, nil
}

type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedStream) Context() context.Context {
	return w.ctx
}
