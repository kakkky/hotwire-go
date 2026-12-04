package broker

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	assert.NotNil(t, New())
}

func TestNewSubscription(t *testing.T) {
	tests := []struct {
		name     string
		closeErr error
	}{
		{
			name:     "Close calls closeFn",
			closeErr: nil,
		},
		{
			name:     "Close returns the error of closeFn",
			closeErr: errors.New("boom"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := make(chan []byte)
			called := 0
			sub := NewSubscription(ch, func() error {
				called++
				return tt.closeErr
			})

			assert.Equal(t, (<-chan []byte)(ch), sub.PayloadCh)
			assert.Equal(t, tt.closeErr, sub.Close())
			assert.Equal(t, 1, called)
		})
	}
}
