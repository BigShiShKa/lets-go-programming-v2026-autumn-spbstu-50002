package wifi_test

import (
	"fmt"

	myWifi "github.com/Hirachi5821/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

var _ myWifi.WiFiHandle = (*WiFiHandle)(nil)

type WiFiHandle struct {
	mock.Mock
}

func (m *WiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	args := m.Called()

	interfaces, _ := args.Get(0).([]*wifi.Interface)

	if err := args.Error(1); err != nil {
		return interfaces, fmt.Errorf("mock interfaces: %w", err)
	}

	return interfaces, nil
}

func NewWiFiHandle(t interface {
	mock.TestingT
	Cleanup(f func())
},
) *WiFiHandle {
	m := &WiFiHandle{}
	m.Mock.Test(t)

	t.Cleanup(func() {
		m.AssertExpectations(t)
	})

	return m
}
