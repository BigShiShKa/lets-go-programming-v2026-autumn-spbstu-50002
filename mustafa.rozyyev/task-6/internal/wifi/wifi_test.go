package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	servicewifi "github.com/r-mustafa-03/task-6/internal/wifi"
	"github.com/stretchr/testify/require"
)

var errNetworkUnavailable = errors.New("network unavailable")

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	t.Run("returns addresses", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		first := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
		second := net.HardwareAddr{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}
		handle.EXPECT().Interfaces().Return([]*wifi.Interface{
			{Name: "wlan0", HardwareAddr: first},
			{Name: "wlan1", HardwareAddr: second},
		}, nil).Once()

		service := servicewifi.New(handle)
		addresses, err := service.GetAddresses()

		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{first, second}, addresses)
	})

	t.Run("returns empty results", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.EXPECT().Interfaces().Return([]*wifi.Interface{}, nil).Once()

		service := servicewifi.New(handle)
		addresses, err := service.GetAddresses()

		require.NoError(t, err)
		require.Empty(t, addresses)
	})

	t.Run("returns interface error", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.EXPECT().Interfaces().Return(nil, errNetworkUnavailable).Once()

		service := servicewifi.New(handle)
		addresses, err := service.GetAddresses()

		require.ErrorIs(t, err, errNetworkUnavailable)
		require.ErrorContains(t, err, "getting interfaces")
		require.Nil(t, addresses)
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("returns interface names", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.EXPECT().Interfaces().Return([]*wifi.Interface{
			{Name: "wlan0"},
			{Name: "wlan1"},
		}, nil).Once()

		service := servicewifi.New(handle)
		names, err := service.GetNames()

		require.NoError(t, err)
		require.Equal(t, []string{"wlan0", "wlan1"}, names)
	})

	t.Run("returns empty results", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.EXPECT().Interfaces().Return([]*wifi.Interface{}, nil).Once()

		service := servicewifi.New(handle)
		names, err := service.GetNames()

		require.NoError(t, err)
		require.Empty(t, names)
	})

	t.Run("returns interface error", func(t *testing.T) {
		t.Parallel()

		handle := NewWiFiHandle(t)
		handle.EXPECT().Interfaces().Return(nil, errNetworkUnavailable).Once()

		service := servicewifi.New(handle)
		names, err := service.GetNames()

		require.ErrorIs(t, err, errNetworkUnavailable)
		require.ErrorContains(t, err, "getting interfaces")
		require.Nil(t, names)
	})
}
