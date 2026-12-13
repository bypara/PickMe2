package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/grpc"
	pb "google.golang.org/grpc/health/grpc_health_v1"
)

type checkClient struct {
	pb.HealthClient
	check func(context.Context, string) (*pb.HealthCheckResponse, error)
}

func (c checkClient) Check(ctx context.Context, in *pb.HealthCheckRequest, _ ...grpc.CallOption) (*pb.HealthCheckResponse, error) {
	return c.check(ctx, in.Service)
}

func TestReadiness(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status pb.HealthCheckResponse_ServingStatus
		err    error
		want   int
	}{
		{"healthy", pb.HealthCheckResponse_SERVING, nil, 200},
		{"storage unavailable", pb.HealthCheckResponse_NOT_SERVING, nil, 503},
		{"rpc unavailable", pb.HealthCheckResponse_UNKNOWN, errors.New("private details"), 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := checkClient{check: func(ctx context.Context, name string) (*pb.HealthCheckResponse, error) {
				if _, ok := ctx.Deadline(); !ok || name != "animals" {
					t.Error("missing deadline or wrong service")
				}
				return &pb.HealthCheckResponse{Status: tc.status}, tc.err
			}}
			handler := New(map[string]pb.HealthClient{"animals": client})
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/ready", nil))
			if w.Code != tc.want || !json.Valid(w.Body.Bytes()) || strings.Contains(w.Body.String(), "private details") {
				t.Errorf("unexpected response: %d %s", w.Code, w.Body)
			}
		})
	}
}

func TestGatewayWithoutServices(t *testing.T) {
	handler := New(nil)
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{"GET", "/api/health", 200}, {"GET", "/api/ready", 503}, {"GET", "/api/unknown", 404}, {"POST", "/api/health", 403},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Header.Set("Origin", "https://other.invalid")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != tc.want || !json.Valid(w.Body.Bytes()) {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body)
		}
	}
}
