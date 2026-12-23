package wifi_test

import (
	"errors"
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/shokerchannel2007-stack/task-6/internal/wifi"
)

var errInterfaces = errors.New("interfaces unavailable")

type handleMock struct {
	mock.Mock
}

func (handle *handleMock) Interfaces() ([]*mdwifi.Interface, error) {
	args := handle.Called()
	ifaces, _ := args.Get(0).([]*mdwifi.Interface)
	err, _ := args.Get(1).(error)

	return ifaces, err
}

func newService(t *testing.T, ifaces []*mdwifi.Interface, err error) wifi.WiFiService {
	t.Helper()

	handle := &handleMock{}
	handle.Test(t)
	handle.On("Interfaces").Return(ifaces, err).Once()

	t.Cleanup(func() {
		handle.AssertExpectations(t)
	})

	return wifi.New(handle)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{2, 0, 0, 0, 0, 1}
	second := net.HardwareAddr{2, 0, 0, 0, 0, 2}
	service := newService(t, []*mdwifi.Interface{
		{Name: "wifi0", HardwareAddr: first},
		{Name: "wifi1", HardwareAddr: second},
	}, nil)

	addresses, err := service.GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, addresses)
}

func TestGetAddressesEmpty(t *testing.T) {
	t.Parallel()

	service := newService(t, nil, nil)

	addresses, err := service.GetAddresses()
	require.NoError(t, err)
	require.NotNil(t, addresses)
	require.Empty(t, addresses)
}

func TestGetAddressesError(t *testing.T) {
	t.Parallel()

	service := newService(t, nil, errInterfaces)

	addresses, err := service.GetAddresses()
	require.ErrorIs(t, err, errInterfaces)
	require.ErrorContains(t, err, "getting interfaces:")
	require.Nil(t, addresses)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	service := newService(t, []*mdwifi.Interface{
		{Name: "wifi0"},
		{Name: "wifi1"},
	}, nil)

	names, err := service.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"wifi0", "wifi1"}, names)
}

func TestGetNamesEmpty(t *testing.T) {
	t.Parallel()

	service := newService(t, nil, nil)

	names, err := service.GetNames()
	require.NoError(t, err)
	require.NotNil(t, names)
	require.Empty(t, names)
}

func TestGetNamesError(t *testing.T) {
	t.Parallel()

	service := newService(t, nil, errInterfaces)

	names, err := service.GetNames()
	require.ErrorIs(t, err, errInterfaces)
	require.ErrorContains(t, err, "getting interfaces:")
	require.Nil(t, names)
}
