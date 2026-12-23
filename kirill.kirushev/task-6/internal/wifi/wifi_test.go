package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	servicewifi "github.com/qwwwf/task-6/internal/wifi"
	"github.com/stretchr/testify/require"
)

var errNetworkUnavailable = errors.New("network unavailable")

func TestGetAddressesSuccess(t *testing.T) {
	t.Parallel()

	wifiMock := NewWiFiHandle(t)

	firstAddress := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	secondAddress := net.HardwareAddr{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}

	interfaces := []*wifi.Interface{
		{
			Name:         "wlan0",
			HardwareAddr: firstAddress,
		},
		{
			Name:         "wlan1",
			HardwareAddr: secondAddress,
		},
	}

	wifiMock.EXPECT().
		Interfaces().
		Return(interfaces, nil).
		Once()

	service := servicewifi.New(wifiMock)

	addresses, err := service.GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{
		firstAddress,
		secondAddress,
	}, addresses)
}

func TestGetAddressesError(t *testing.T) {
	t.Parallel()

	wifiMock := NewWiFiHandle(t)

	expectedErr := errNetworkUnavailable

	wifiMock.EXPECT().
		Interfaces().
		Return(nil, expectedErr).
		Once()

	service := servicewifi.New(wifiMock)

	addresses, err := service.GetAddresses()

	require.ErrorIs(t, err, expectedErr)
	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, addresses)
}

func TestGetNamesSuccess(t *testing.T) {
	t.Parallel()

	wifiMock := NewWiFiHandle(t)

	interfaces := []*wifi.Interface{
		{Name: "wlan0"},
		{Name: "wlan1"},
	}

	wifiMock.EXPECT().
		Interfaces().
		Return(interfaces, nil).
		Once()

	service := servicewifi.New(wifiMock)

	names, err := service.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan1"}, names)
}

func TestGetNamesError(t *testing.T) {
	t.Parallel()

	wifiMock := NewWiFiHandle(t)

	expectedErr := errNetworkUnavailable

	wifiMock.EXPECT().
		Interfaces().
		Return(nil, expectedErr).
		Once()

	service := servicewifi.New(wifiMock)

	names, err := service.GetNames()

	require.ErrorIs(t, err, expectedErr)
	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, names)
}
