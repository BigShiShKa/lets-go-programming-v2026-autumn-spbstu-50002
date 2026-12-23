package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/Ziptor/task-6/internal/wifi"
	driver "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

type fakeAdapter struct {
	devices []*driver.Interface
	err     error
}

func (a fakeAdapter) Interfaces() ([]*driver.Interface, error) {
	return a.devices, a.err
}

func TestInterfaces(t *testing.T) {
	t.Parallel()

	home := net.HardwareAddr{2, 0, 0, 0, 0, 1}
	guest := net.HardwareAddr{2, 0, 0, 0, 0, 2}
	service := wifi.New(fakeAdapter{devices: []*driver.Interface{
		{Name: "en1", HardwareAddr: guest},
		{Name: "en0", HardwareAddr: home},
	}})

	names, err := service.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"en1", "en0"}, names)

	addresses, err := service.GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{guest, home}, addresses)
}

func TestNoInterfaces(t *testing.T) {
	t.Parallel()

	service := wifi.New(fakeAdapter{})
	names, err := service.GetNames()
	require.NoError(t, err)
	require.Empty(t, names)

	addresses, err := service.GetAddresses()
	require.NoError(t, err)
	require.Empty(t, addresses)
}

var errOffline = errors.New("adapter offline")

func TestAdapterError(t *testing.T) {
	t.Parallel()

	service := wifi.New(fakeAdapter{err: errOffline})
	names, err := service.GetNames()
	require.ErrorIs(t, err, errOffline)
	require.Nil(t, names)

	addresses, err := service.GetAddresses()
	require.ErrorIs(t, err, errOffline)
	require.Nil(t, addresses)
}
