package wifi_test

import (
	"net"
	"testing"

	mdlayherwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	"github.com/BigShiShKa/task-6/internal/wifi"
)

//go:generate go run github.com/vektra/mockery/v2@v2.43.2 --name=WiFiHandle --outpkg=wifi_test --testonly --filename=mock_wifi_handle_test.go --structname=MockWiFiHandle --disable-version-string --output=.

func TestWiFiServiceGetAddresses(t *testing.T) {
	t.Parallel()

	interfacesErr := net.ErrClosed
	tests := []struct {
		name       string
		interfaces []*mdlayherwifi.Interface
		err        error
		want       []net.HardwareAddr
	}{
		{
			name: "multiple interfaces",
			interfaces: []*mdlayherwifi.Interface{
				{Name: "wlan0", HardwareAddr: net.HardwareAddr{0x02, 0x11, 0x22, 0x33, 0x44, 0x55}},
				{Name: "wlan1", HardwareAddr: net.HardwareAddr{0x02, 0xaa, 0xbb, 0xcc, 0xdd, 0xee}},
			},
			want: []net.HardwareAddr{
				{0x02, 0x11, 0x22, 0x33, 0x44, 0x55},
				{0x02, 0xaa, 0xbb, 0xcc, 0xdd, 0xee},
			},
		},
		{
			name: "nil interfaces",
			want: []net.HardwareAddr{},
		},
		{
			name:       "empty interfaces",
			interfaces: []*mdlayherwifi.Interface{},
			want:       []net.HardwareAddr{},
		},
		{
			name:       "interface without address",
			interfaces: []*mdlayherwifi.Interface{{Name: "wlan0"}},
			want:       []net.HardwareAddr{nil},
		},
		{
			name:       "interfaces error",
			interfaces: []*mdlayherwifi.Interface{{Name: "wlan0"}},
			err:        interfacesErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handle := NewMockWiFiHandle(t)
			handle.On("Interfaces").Return(tt.interfaces, tt.err).Once()

			addresses, err := wifi.New(handle).GetAddresses()
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
				require.ErrorContains(t, err, "getting interfaces:")
				require.Nil(t, addresses)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, addresses)
		})
	}
}

func TestWiFiServiceGetNames(t *testing.T) {
	t.Parallel()

	interfacesErr := net.ErrClosed
	tests := []struct {
		name       string
		interfaces []*mdlayherwifi.Interface
		err        error
		want       []string
	}{
		{
			name: "multiple interfaces",
			interfaces: []*mdlayherwifi.Interface{
				{Name: "wlan1", HardwareAddr: net.HardwareAddr{0x02, 0x11, 0x22, 0x33, 0x44, 0x55}},
				{Name: "wlan0", HardwareAddr: net.HardwareAddr{0x02, 0xaa, 0xbb, 0xcc, 0xdd, 0xee}},
			},
			want: []string{"wlan1", "wlan0"},
		},
		{
			name: "nil interfaces",
			want: []string{},
		},
		{
			name:       "empty interfaces",
			interfaces: []*mdlayherwifi.Interface{},
			want:       []string{},
		},
		{
			name:       "interface without name",
			interfaces: []*mdlayherwifi.Interface{{}},
			want:       []string{""},
		},
		{
			name:       "interfaces error",
			interfaces: []*mdlayherwifi.Interface{{Name: "wlan0"}},
			err:        interfacesErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handle := NewMockWiFiHandle(t)
			handle.On("Interfaces").Return(tt.interfaces, tt.err).Once()

			names, err := wifi.New(handle).GetNames()
			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
				require.ErrorContains(t, err, "getting interfaces:")
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, names)
		})
	}
}
