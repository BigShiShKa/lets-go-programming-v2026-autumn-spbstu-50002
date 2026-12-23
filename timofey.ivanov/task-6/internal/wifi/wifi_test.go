package wifi_test

import (
	"errors"
	"net"
	"testing"

	service "task-6/internal/wifi"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errExpected = errors.New("expected error")

func testInterfaces() []*wifi.Interface {
	return []*wifi.Interface{
		{Name: "wlan0", HardwareAddr: net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}},
		{Name: "wlan1", HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}},
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.EXPECT().Interfaces().Return(testInterfaces(), nil).Once()

		got, err := service.New(handle).GetAddresses()

		require.NoError(t, err)
		assert.Equal(t, []net.HardwareAddr{
			testInterfaces()[0].HardwareAddr,
			testInterfaces()[1].HardwareAddr,
		}, got)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.EXPECT().Interfaces().Return(nil, errExpected).Once()

		got, err := service.New(handle).GetAddresses()

		require.ErrorIs(t, err, errExpected)
		require.ErrorContains(t, err, "getting interfaces")
		assert.Nil(t, got)
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.EXPECT().Interfaces().Return(testInterfaces(), nil).Once()

		got, err := service.New(handle).GetNames()

		require.NoError(t, err)
		assert.Equal(t, []string{"wlan0", "wlan1"}, got)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.EXPECT().Interfaces().Return(nil, errExpected).Once()

		got, err := service.New(handle).GetNames()

		require.ErrorIs(t, err, errExpected)
		require.ErrorContains(t, err, "getting interfaces")
		assert.Nil(t, got)
	})
}
