package v1

import (
	"context"
	"errors"

	"github.com/gofrs/uuid"

	"profile/internal/infrastructure/gateway/pricing"
	pb "profile/internal/pkg/pb/profile/profile/v1"
)

func (i *Implementation) GetDiscount(ctx context.Context, request *pb.GetDiscountRequest) (*pb.GetDiscountResponse, error) {
	result, err := i.usecases.GetDiscount.Execute(ctx, uuid.FromStringOrNil(request.GetUserId()))
	if errors.Is(err, pricing.ErrPricingUnavailable) {
		return &pb.GetDiscountResponse{
			DiscountPercent: 0,
			Degraded:        true,
			Source:          "fallback",
		}, nil
	}

	if err != nil {
		return nil, err
	}
	return &pb.GetDiscountResponse{
		DiscountPercent:     result.Percent,
		CompletedTripsCount: result.CompletedTripsCount,
		Degraded:            result.Degraded,
		Source:              result.Source,
	}, nil
}
