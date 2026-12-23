package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "github.com/Qw1sstzzz/task-6/internal/wifi"
)

var errInterfaces = errors.New("interfaces failed")

var _ myWifi.WiFiHandle = (*WiFiHandle)(nil)

type wifiTestCase struct {
	name      string
	ifaces    []*wifi.Interface
	err       error
	wantAddrs []net.HardwareAddr
	wantNames []string
}

func wifiTestCases() []wifiTestCase {
	first := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	second := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}

	return []wifiTestCase{
		{
			name: "success",
			ifaces: []*wifi.Interface{
				{Name: "wlan0", HardwareAddr: first},
				{Name: "wlan1", HardwareAddr: second},
			},
			wantAddrs: []net.HardwareAddr{first, second},
			wantNames: []string{"wlan0", "wlan1"},
		},
		{
			name:      "single interface",
			ifaces:    []*wifi.Interface{{Name: "wlan0", HardwareAddr: first}},
			wantAddrs: []net.HardwareAddr{first},
			wantNames: []string{"wlan0"},
		},
		{
			name:      "interface without name and address",
			ifaces:    []*wifi.Interface{{}},
			wantAddrs: []net.HardwareAddr{nil},
			wantNames: []string{""},
		},
		{
			name:      "empty list",
			ifaces:    []*wifi.Interface{},
			wantAddrs: []net.HardwareAddr{},
			wantNames: []string{},
		},
		{
			name:      "no interfaces",
			wantAddrs: []net.HardwareAddr{},
			wantNames: []string{},
		},
		{
			name: "interfaces error",
			err:  errInterfaces,
		},
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	mockWiFi := NewWiFiHandle(t)

	require.Same(t, mockWiFi, myWifi.New(mockWiFi).WiFi)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, tc := range wifiTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(tc.ifaces, tc.err).Once()

			got, err := myWifi.New(mockWiFi).GetAddresses()

			require.ErrorIs(t, err, tc.err)

			if tc.err != nil {
				require.ErrorContains(t, err, "getting interfaces")
			}

			require.Equal(t, tc.wantAddrs, got)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, tc := range wifiTestCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewWiFiHandle(t)
			mockWiFi.On("Interfaces").Return(tc.ifaces, tc.err).Once()

			got, err := myWifi.New(mockWiFi).GetNames()

			require.ErrorIs(t, err, tc.err)

			if tc.err != nil {
				require.ErrorContains(t, err, "getting interfaces")
			}

			require.Equal(t, tc.wantNames, got)
		})
	}
}
