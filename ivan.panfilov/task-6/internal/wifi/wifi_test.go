package wifi_test

import (
	"errors"
	"net"
	"testing"

	myWifi "github.com/Waffletsa1/task-6/internal/wifi"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errExpected = errors.New("ExpectedError")

type rowTestSysInfo struct {
	addrs       []string
	errExpected error
}

func testTable() []rowTestSysInfo {
	return []rowTestSysInfo{
		{
			addrs: []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
		},
		{
			errExpected: errExpected,
		},
	}
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	for i, row := range testTable() {
		mockWifi := NewWiFiHandle(t)
		wifiService := myWifi.New(mockWifi)

		mockWifi.On("Interfaces").Return(mockIfaces(row.addrs), row.errExpected)

		actualAddrs, err := wifiService.GetAddresses()

		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d", i)
			require.Nil(t, actualAddrs, "row: %d", i)

			continue
		}

		require.NoError(t, err, "row: %d", i)
		require.Equal(t, parseMCs(row.addrs), actualAddrs, "row: %d", i)
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	for i, row := range testTable() {
		mockWifi := NewWiFiHandle(t)
		wifiService := myWifi.New(mockWifi)

		mockWifi.On("Interfaces").Return(mockIfaces(row.addrs), row.errExpected)

		actualNames, err := wifiService.GetNames()

		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d", i)
			require.Nil(t, actualNames, "row: %d", i)

			continue
		}

		require.NoError(t, err, "row: %d", i)
		require.Equal(t, mockIfaceNames(row.addrs), actualNames, "row: %d", i)
	}
}

func mockIfaces(addrs []string) []*wifi.Interface {
	interfaces := make([]*wifi.Interface, 0, len(addrs))

	for i, addrStr := range addrs {
		hwAddr := parseMAC(addrStr)
		if hwAddr == nil {
			continue
		}

		iface := &wifi.Interface{
			Index:        i + 1,
			Name:         ifaceName(i),
			HardwareAddr: hwAddr,
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces
}

func ifaceName(i int) string {
	return "eth" + string(rune('0'+i+1))
}

func mockIfaceNames(addrs []string) []string {
	names := make([]string, 0, len(addrs))
	for i := range addrs {
		names = append(names, ifaceName(i))
	}

	return names
}

func parseMCs(macStr []string) []net.HardwareAddr {
	addrs := make([]net.HardwareAddr, 0, len(macStr))
	for _, addr := range macStr {
		addrs = append(addrs, parseMAC(addr))
	}

	return addrs
}

func parseMAC(macStr string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(macStr)
	if err != nil {
		return nil
	}

	return hwAddr
}
