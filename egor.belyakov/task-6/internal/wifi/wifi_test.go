package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/Dadnsall/task-6/internal/wifi"
	wifilib "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errInterfaces = errors.New("interfaces unavailable")

func TestWiFiServiceInterfaces(t *testing.T) {
	t.Parallel()

	first, err := net.ParseMAC("02:00:00:00:00:01")
	require.NoError(t, err)

	second, err := net.ParseMAC("02:00:00:00:00:02")
	require.NoError(t, err)

	tests := []struct {
		name       string
		interfaces []*wifilib.Interface
		addresses  []net.HardwareAddr
		names      []string
		err        error
	}{
		{
			name: "returns addresses and names in interface order",
			interfaces: []*wifilib.Interface{
				{Name: "wifi1", HardwareAddr: first},
				{Name: "wifi0", HardwareAddr: second},
			},
			addresses: []net.HardwareAddr{first, second},
			names:     []string{"wifi1", "wifi0"},
		},
		{
			name:      "empty result",
			addresses: []net.HardwareAddr{},
			names:     []string{},
		},
		{
			name: "interfaces error",
			err:  errInterfaces,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := NewMockWiFiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, tc.err).Twice()
			service := wifi.New(handle)

			addresses, addressesErr := service.GetAddresses()
			names, namesErr := service.GetNames()

			require.Equal(t, tc.addresses, addresses)
			require.Equal(t, tc.names, names)

			if tc.err == nil {
				require.NoError(t, addressesErr)
				require.NoError(t, namesErr)

				return
			}

			require.ErrorIs(t, addressesErr, tc.err)
			require.ErrorIs(t, namesErr, tc.err)
			require.ErrorContains(t, addressesErr, "getting interfaces:")
			require.ErrorContains(t, namesErr, "getting interfaces:")
		})
	}
}
