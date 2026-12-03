package main

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc"
)

func TestNormalizePathPrefix(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "empty", input: "", want: ""},
		{name: "with slashes", input: "/catalog-astro", want: "/catalog-astro"},
		{name: "without leading slash", input: "catalog-astro", want: "/catalog-astro"},
		{name: "trim surrounding slashes", input: "//catalog-astro/", want: "/catalog-astro"},
		{name: "root is not a prefix", input: "/", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizePathPrefix(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("normalizePathPrefix(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("normalizePathPrefix(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestPathPrefixUnaryInterceptor(t *testing.T) {
	var gotMethod string
	interceptor := pathPrefixUnaryInterceptor("/catalog-astro")
	err := interceptor(context.Background(), "/example.Service/Call", nil, nil, nil,
		func(_ context.Context, method string, _, _ any, _ *grpc.ClientConn, _ ...grpc.CallOption) error {
			gotMethod = method
			return nil
		})
	if err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}
	if want := "/catalog-astro/example.Service/Call"; gotMethod != want {
		t.Errorf("method = %q, want %q", gotMethod, want)
	}
}

func TestPathPrefixStreamInterceptor(t *testing.T) {
	var gotMethod string
	wantErr := errors.New("streamer called")
	interceptor := pathPrefixStreamInterceptor("/catalog-astro")
	_, err := interceptor(context.Background(), nil, nil, "/example.Service/Call",
		func(_ context.Context, _ *grpc.StreamDesc, _ *grpc.ClientConn, method string, _ ...grpc.CallOption) (grpc.ClientStream, error) {
			gotMethod = method
			return nil, wantErr
		})
	if !errors.Is(err, wantErr) {
		t.Fatalf("interceptor error = %v, want %v", err, wantErr)
	}
	if want := "/catalog-astro/example.Service/Call"; gotMethod != want {
		t.Errorf("method = %q, want %q", gotMethod, want)
	}
}
