package wifi_test

import (
	"errors"
	"net"
	"testing"

	service "github.com/hjnhjnhjncf/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errDevice = errors.New("device unavailable")

type mockWiFi struct {
	interfaces []*wifi.Interface
	err        error
	calls      int
}

func (m *mockWiFi) Interfaces() ([]*wifi.Interface, error) {
	m.calls++

	return m.interfaces, m.err
}

func TestWiFiService(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0, 1, 2, 3, 4, 5}
	second := net.HardwareAddr{6, 7, 8, 9, 10, 11}

	for _, tc := range []struct {
		name       string
		interfaces []*wifi.Interface
		names      []string
		addresses  []net.HardwareAddr
		err        error
	}{
		{
			name:       "multiple",
			interfaces: []*wifi.Interface{{Name: "wlan1", HardwareAddr: first}, {Name: "wlan0", HardwareAddr: second}},
			names:      []string{"wlan1", "wlan0"},
			addresses:  []net.HardwareAddr{first, second},
		},
		{name: "empty", names: []string{}, addresses: []net.HardwareAddr{}},
		{name: "failure", err: errDevice},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mock := &mockWiFi{interfaces: tc.interfaces, err: tc.err}
			client := service.New(mock)
			names, err := client.GetNames()
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.names, names)
			require.Equal(t, 1, mock.calls)

			addresses, err := client.GetAddresses()
			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.addresses, addresses)
			require.Equal(t, 2, mock.calls)
		})
	}
}
