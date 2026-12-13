package main

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	pb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

func TestHealthChecksBothStores(t *testing.T) {
	var offline bool
	server := healthServer{name: "verification", probes: []func(context.Context) error{
		func(context.Context) error { return nil },
		func(context.Context) error {
			if offline {
				return errors.New("offline")
			}
			return nil
		},
	}}
	for _, want := range []pb.HealthCheckResponse_ServingStatus{pb.HealthCheckResponse_SERVING, pb.HealthCheckResponse_NOT_SERVING, pb.HealthCheckResponse_SERVING} {
		offline = want == pb.HealthCheckResponse_NOT_SERVING
		resp, err := server.Check(t.Context(), &pb.HealthCheckRequest{Service: "verification"})
		if err != nil || resp.GetStatus() != want {
			t.Fatalf("status = %v, err = %v", resp, err)
		}
	}
	_, err := server.Check(t.Context(), &pb.HealthCheckRequest{Service: "users"})
	if status.Code(err) != codes.NotFound {
		t.Errorf("wrong service: %v", err)
	}
}
