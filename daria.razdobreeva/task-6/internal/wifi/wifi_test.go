package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "github.com/Dobriash113/task-6/internal/wifi"
)

var errExpected = errors.New("expected error")

func firstMAC() net.HardwareAddr {
	return net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
}

func secondMAC() net.HardwareAddr {
	return net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
}

func testInterfaces() []*wifi.Interface {
	return []*wifi.Interface{
		{Name: "wlan0", HardwareAddr: firstMAC()},
		{Name: "wlan1", HardwareAddr: secondMAC()},
	}
}

func runCases[T any](
	t *testing.T,
	success []T,
	call func(service myWifi.WiFiService) ([]T, error),
) {
	t.Helper()

	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		err        error
		expected   []T
	}{
		{
			name:       "success",
			interfaces: testInterfaces(),
			err:        nil,
			expected:   success,
		},
		{
			name:       "no interfaces",
			interfaces: []*wifi.Interface{},
			err:        nil,
			expected:   []T{},
		},
		{
			name:       "interfaces error",
			interfaces: nil,
			err:        errExpected,
			expected:   nil,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(testCase.interfaces, testCase.err)

			result, err := call(myWifi.New(handle))

			if testCase.err != nil {
				require.ErrorIs(t, err, testCase.err)
				require.Nil(t, result)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expected, result)
		})
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	service := myWifi.New(handle)

	require.Equal(t, handle, service.WiFi)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	runCases(t, []net.HardwareAddr{firstMAC(), secondMAC()},
		func(service myWifi.WiFiService) ([]net.HardwareAddr, error) {
			return service.GetAddresses()
		})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runCases(t, []string{"wlan0", "wlan1"},
		func(service myWifi.WiFiService) ([]string, error) {
			return service.GetNames()
		})
}
