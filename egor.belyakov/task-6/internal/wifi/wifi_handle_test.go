package wifi_test

import (
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type MockWiFiHandle struct {
	mock.Mock
}

func (handle *MockWiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	ret := handle.Called()

	if len(ret) == 0 {
		panic("no return value specified for Interfaces")
	}

	if callback, ok := ret.Get(0).(func() ([]*wifi.Interface, error)); ok {
		return callback()
	}

	var interfaces []*wifi.Interface

	switch value := ret.Get(0).(type) {
	case func() []*wifi.Interface:
		interfaces = value()
	case []*wifi.Interface:
		interfaces = value
	case nil:
	default:
		panic("Interfaces expects a slice of WiFi interfaces")
	}

	switch value := ret.Get(1).(type) {
	case func() error:
		return interfaces, value()
	case error:
		return interfaces, value
	default:
		if value != nil {
			panic("Interfaces expects an error")
		}
	}

	return interfaces, nil
}

type mockTestingT interface {
	mock.TestingT
	Cleanup(cleanup func())
}

func NewMockWiFiHandle(t mockTestingT) *MockWiFiHandle {
	handle := &MockWiFiHandle{}
	handle.Test(t)

	t.Cleanup(func() { handle.AssertExpectations(t) })

	return handle
}
