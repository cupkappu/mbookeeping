package grpchandler

import (
	"context"

	"rate_service/api/proto/rate"
	"rate_service/internal/service"

	"go.uber.org/zap"
	grpccodes "google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Server implements the RateService gRPC server.
type Server struct {
	rate.UnimplementedRateServiceServer
	svc    *service.RateService
	logger *zap.Logger
}

// NewServer creates a new gRPC server.
func NewServer(svc *service.RateService, logger *zap.Logger) *Server {
	return &Server{
		svc:    svc,
		logger: logger,
	}
}

// GetRate retrieves the exchange rate for a base/quote pair.
func (s *Server) GetRate(ctx context.Context, req *rate.GetRateRequest) (*rate.Rate, error) {
	if req.Base == "" || req.Quote == "" {
		return nil, status.Error(grpccodes.InvalidArgument, "base and quote are required")
	}

	rateData, err := s.svc.GetRate(ctx, req.Base, req.Quote)
	if err != nil {
		s.logger.Error("Failed to get rate",
			zap.String("base", req.Base),
			zap.String("quote", req.Quote),
			zap.Error(err))
		return nil, status.Errorf(grpccodes.NotFound, "rate not found for %s/%s: %v", req.Base, req.Quote, err)
	}

	return &rate.Rate{
		Base:      rateData.Base,
		Quote:     rateData.Quote,
		Value:     rateData.Value,
		Source:    rateData.Source,
		UpdatedAt: rateData.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}, nil
}

// GetRateBatch retrieves rates for multiple pairs.
func (s *Server) GetRateBatch(ctx context.Context, req *rate.GetRateBatchRequest) (*rate.GetRateBatchResponse, error) {
	if len(req.Pairs) == 0 {
		return nil, status.Error(grpccodes.InvalidArgument, "pairs are required")
	}

	pairs := make([][2]string, 0, len(req.Pairs))
	for _, p := range req.Pairs {
		pairs = append(pairs, [2]string{p.Base, p.Quote})
	}

	rates, err := s.svc.GetRateBatch(ctx, pairs)
	if err != nil {
		s.logger.Error("Failed to get batch rates", zap.Error(err))
		return nil, status.Errorf(grpccodes.Internal, "failed to get batch rates: %v", err)
	}

	response := &rate.GetRateBatchResponse{
		Rates: make([]*rate.Rate, 0, len(rates)),
	}

	for _, r := range rates {
		response.Rates = append(response.Rates, &rate.Rate{
			Base:      r.Base,
			Quote:     r.Quote,
			Value:     r.Value,
			Source:    r.Source,
			UpdatedAt: r.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	return response, nil
}

// Convert converts an amount from one currency to another.
func (s *Server) Convert(ctx context.Context, req *rate.ConvertRequest) (*rate.ConvertResponse, error) {
	if req.From == "" || req.To == "" || req.Amount <= 0 {
		return nil, status.Error(grpccodes.InvalidArgument, "from, to, and positive amount are required")
	}

	converted, err := s.svc.Convert(ctx, req.Amount, req.From, req.To)
	if err != nil {
		s.logger.Error("Conversion failed",
			zap.String("from", req.From),
			zap.String("to", req.To),
			zap.Float64("amount", req.Amount),
			zap.Error(err))
		return nil, status.Errorf(grpccodes.InvalidArgument, "conversion failed: %v", err)
	}

	// Get the rate for reference
	rateData, _ := s.svc.GetRate(ctx, req.From, req.To)

	response := &rate.ConvertResponse{
		From:      req.From,
		To:        req.To,
		Amount:    req.Amount,
		Converted: converted,
	}
	if rateData != nil {
		response.Rate = rateData.Value
	}

	return response, nil
}
