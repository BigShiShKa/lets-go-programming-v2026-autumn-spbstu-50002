package wifi_test

import (
	"errors"
	"net"
	"reflect"
	"testing"

	mdwifi "github.com/mdlayher/wifi"

	"github.com/Ministrius/task-6/internal/wifi"
)

var errInterfacesUnavailable = errors.New("interfaces unavailable")

func newWiFiService() (*MockWiFiHandle, wifi.WiFiService) {
	handle := &MockWiFiHandle{}

	return handle, wifi.New(handle)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		handle, service := newWiFiService()

		firstAddr := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
		secondAddr := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}

		interfaces := []*mdwifi.Interface{
			{Name: "wlan0", HardwareAddr: firstAddr},
			{Name: "wlan1", HardwareAddr: secondAddr},
		}

		handle.On("Interfaces").Return(interfaces, nil).Once()

		addresses, err := service.GetAddresses()
		if err != nil {
			t.Fatalf("GetAddresses() error = %v", err)
		}

		want := []net.HardwareAddr{firstAddr, secondAddr}
		if !reflect.DeepEqual(addresses, want) {
			t.Errorf("GetAddresses() = %v, want %v", addresses, want)
		}

		handle.AssertExpectations(t)
	})

	t.Run("empty interfaces", func(t *testing.T) {
		t.Parallel()

		handle, service := newWiFiService()

		handle.On("Interfaces").
			Return([]*mdwifi.Interface{}, nil).
			Once()

		addresses, err := service.GetAddresses()
		if err != nil {
			t.Fatalf("GetAddresses() error = %v", err)
		}

		if addresses == nil || len(addresses) != 0 {
			t.Errorf("GetAddresses() = %v, want empty slice", addresses)
		}

		handle.AssertExpectations(t)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		handle, service := newWiFiService()

		handle.On("Interfaces").
			Return([]*mdwifi.Interface(nil), errInterfacesUnavailable).
			Once()

		addresses, err := service.GetAddresses()
		if !errors.Is(err, errInterfacesUnavailable) {
			t.Errorf("GetAddresses() error = %v, want %v", err, errInterfacesUnavailable)
		}

		if addresses != nil {
			t.Errorf("GetAddresses() = %v, want nil", addresses)
		}

		handle.AssertExpectations(t)
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		handle, service := newWiFiService()

		interfaces := []*mdwifi.Interface{
			{Name: "wlan0"},
			{Name: "wlan1"},
		}

		handle.On("Interfaces").Return(interfaces, nil).Once()

		names, err := service.GetNames()
		if err != nil {
			t.Fatalf("GetNames() error = %v", err)
		}

		want := []string{"wlan0", "wlan1"}
		if !reflect.DeepEqual(names, want) {
			t.Errorf("GetNames() = %v, want %v", names, want)
		}

		handle.AssertExpectations(t)
	})

	t.Run("empty interfaces", func(t *testing.T) {
		t.Parallel()

		handle, service := newWiFiService()

		handle.On("Interfaces").
			Return([]*mdwifi.Interface{}, nil).
			Once()

		names, err := service.GetNames()
		if err != nil {
			t.Fatalf("GetNames() error = %v", err)
		}

		if names == nil || len(names) != 0 {
			t.Errorf("GetNames() = %v, want empty slice", names)
		}

		handle.AssertExpectations(t)
	})

	t.Run("interfaces error", func(t *testing.T) {
		t.Parallel()

		handle, service := newWiFiService()

		handle.On("Interfaces").
			Return([]*mdwifi.Interface(nil), errInterfacesUnavailable).
			Once()

		names, err := service.GetNames()
		if !errors.Is(err, errInterfacesUnavailable) {
			t.Errorf("GetNames() error = %v, want %v", err, errInterfacesUnavailable)
		}

		if names != nil {
			t.Errorf("GetNames() = %v, want nil", names)
		}

		handle.AssertExpectations(t)
	})
}
