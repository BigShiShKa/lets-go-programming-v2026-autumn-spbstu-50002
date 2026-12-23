package wifi_test

import (
	"errors"
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	wifisvc "github.com/ssealzz/task-6/internal/wifi"
)

const (
	nameFirst        = "wlan0"
	nameSecond       = "wlan1"
	macFirst         = "00:11:22:33:44:55"
	macSecond        = "aa:bb:cc:dd:ee:ff"
	prefixInterfaces = "getting interfaces"
)

var errTest = errors.New("test error")

func newService(t *testing.T, interfaces []*mdwifi.Interface, err error) wifisvc.WiFiService {
	t.Helper()

	handle := wifisvc.NewMockWiFiHandle(t)
	handle.On("Interfaces").Return(interfaces, err)

	return wifisvc.New(handle)
}

func mustParseMAC(t *testing.T, value string) net.HardwareAddr {
	t.Helper()

	addr, err := net.ParseMAC(value)
	require.NoError(t, err)

	return addr
}

func TestNew(t *testing.T) {
	t.Parallel()

	handle := wifisvc.NewMockWiFiHandle(t)
	service := wifisvc.New(handle)

	require.Equal(t, handle, service.WiFi)
}

func TestGetAddressesSuccess(t *testing.T) {
	t.Parallel()

	first := mustParseMAC(t, macFirst)
	second := mustParseMAC(t, macSecond)
	service := newService(t, []*mdwifi.Interface{
		{Name: nameFirst, HardwareAddr: first},
		{Name: nameSecond, HardwareAddr: second},
	}, nil)

	got, err := service.GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, got)
}

func TestGetAddressesEmpty(t *testing.T) {
	t.Parallel()

	service := newService(t, []*mdwifi.Interface{}, nil)

	got, err := service.GetAddresses()

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestGetAddressesError(t *testing.T) {
	t.Parallel()

	service := newService(t, nil, errTest)

	got, err := service.GetAddresses()

	require.ErrorIs(t, err, errTest)
	require.ErrorContains(t, err, prefixInterfaces)
	require.Nil(t, got)
}

func TestGetNamesSuccess(t *testing.T) {
	t.Parallel()

	service := newService(t, []*mdwifi.Interface{
		{Name: nameFirst},
		{Name: nameSecond},
	}, nil)

	got, err := service.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{nameFirst, nameSecond}, got)
}

func TestGetNamesEmpty(t *testing.T) {
	t.Parallel()

	service := newService(t, []*mdwifi.Interface{}, nil)

	got, err := service.GetNames()

	require.NoError(t, err)
	require.Empty(t, got)
}

func TestGetNamesError(t *testing.T) {
	t.Parallel()

	service := newService(t, nil, errTest)

	got, err := service.GetNames()

	require.ErrorIs(t, err, errTest)
	require.ErrorContains(t, err, prefixInterfaces)
	require.Nil(t, got)
}
