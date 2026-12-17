package service

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type timestampSupport struct{}

func (timestampSupport) timestamp(value *time.Time) *timestamppb.Timestamp {
	if value == nil {
		return nil
	}
	return timestamppb.New(*value)
}
