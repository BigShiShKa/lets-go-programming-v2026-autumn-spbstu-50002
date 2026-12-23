package wifi_test

import (
	"errors"
	"net"
	"testing"

	srv "github.com/feodorpol2006-crypto/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errNoNet = errors.New("network unavailable")

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mock := NewWiFiHandle(t)
		first := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
		second := net.HardwareAddr{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}

		interfaces := []*wifi.Interface{
			{Name: "wlan0", HardwareAddr: first},
			{Name: "wlan1", HardwareAddr: second},
		}

		mock.EXPECT().Interfaces().Return(interfaces, nil).Once()

		addrs, err := srv.New(mock).GetAddresses()

		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{first, second}, addrs)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		mock := NewWiFiHandle(t)
		expected := errNoNet

		mock.EXPECT().Interfaces().Return(nil, expected).Once()

		addrs, err := srv.New(mock).GetAddresses()

		require.ErrorIs(t, err, expected)
		require.ErrorContains(t, err, "getting interfaces")
		require.Nil(t, addrs)
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mock := NewWiFiHandle(t)

		interfaces := []*wifi.Interface{
			{Name: "wlan0"},
			{Name: "wlan1"},
		}

		mock.EXPECT().Interfaces().Return(interfaces, nil).Once()

		names, err := srv.New(mock).GetNames()

		require.NoError(t, err)
		require.Equal(t, []string{"wlan0", "wlan1"}, names)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		mock := NewWiFiHandle(t)
		expected := errNoNet

		mock.EXPECT().Interfaces().Return(nil, expected).Once()

		names, err := srv.New(mock).GetNames()

		require.ErrorIs(t, err, expected)
		require.ErrorContains(t, err, "getting interfaces")
		require.Nil(t, names)
	})
}
