package controller

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	metalmachine "github.com/metal-stack/metal-go/api/client/machine"
	"github.com/metal-stack/metal-lib/httperrors"
)

func TestIsNoMachineAvailable(t *testing.T) {
	allocateErr := func(code int, msg string) error {
		e := metalmachine.NewAllocateMachineDefault(code)
		e.Payload = &httperrors.HTTPErrorResponse{StatusCode: code, Message: msg}
		return e
	}

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "no error", err: nil, want: false},
		{name: "unrelated error", err: errors.New("connection refused"), want: false},
		{name: "no machine available", err: allocateErr(http.StatusUnprocessableEntity, "no machine available"), want: true},
		{name: "wrapped no machine available", err: fmt.Errorf("wrapped: %w", allocateErr(http.StatusUnprocessableEntity, "no machine available")), want: true},
		{name: "other unprocessable entity", err: allocateErr(http.StatusUnprocessableEntity, "image is not valid"), want: false},
		{name: "other status code", err: allocateErr(http.StatusInternalServerError, "no machine available"), want: false},
		{name: "no payload", err: metalmachine.NewAllocateMachineDefault(http.StatusUnprocessableEntity), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isNoMachineAvailable(tt.err); got != tt.want {
				t.Errorf("isNoMachineAvailable() = %v, want %v", got, tt.want)
			}
		})
	}
}
