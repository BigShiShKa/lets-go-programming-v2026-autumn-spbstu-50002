package wifi_test

import (
	"fmt"

	wifi "github.com/mdlayher/wifi"
	mock "github.com/stretchr/testify/mock"
)

type WiFiHandle struct {
	mock.Mock
}

type WiFiHandleExpecter struct {
	mock *mock.Mock
}

func (_m *WiFiHandle) EXPECT() *WiFiHandleExpecter {
	return &WiFiHandleExpecter{mock: &_m.Mock}
}

func (_m *WiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	ret := _m.Called()

	if len(ret) == 0 {
		panic("no return value specified for Interfaces")
	}

	var r0 []*wifi.Interface

	var r1 error

	if rf, ok := ret.Get(0).(func() ([]*wifi.Interface, error)); ok {
		return rf()
	}

	if rf, ok := ret.Get(0).(func() []*wifi.Interface); ok {
		r0 = rf()
	} else if value := ret.Get(0); value != nil {
		interfaces, ok := value.([]*wifi.Interface)
		if !ok {
			panic(fmt.Sprintf("unexpected return type for Interfaces: %T", value))
		}

		r0 = interfaces
	}

	if rf, ok := ret.Get(1).(func() error); ok {
		r1 = rf()
	} else {
		if err := ret.Error(1); err != nil {
			r1 = fmt.Errorf("mock Interfaces: %w", err)
		}
	}

	return r0, r1
}

type WiFiHandleInterfacesCall struct {
	*mock.Call
}

func (_e *WiFiHandleExpecter) Interfaces() *WiFiHandleInterfacesCall {
	return &WiFiHandleInterfacesCall{Call: _e.mock.On("Interfaces")}
}

func (_c *WiFiHandleInterfacesCall) Run(run func()) *WiFiHandleInterfacesCall {
	_c.Call.Run(func(args mock.Arguments) {
		run()
	})

	return _c
}

func (_c *WiFiHandleInterfacesCall) Return(_a0 []*wifi.Interface, _a1 error) *WiFiHandleInterfacesCall {
	_c.Call.Return(_a0, _a1)

	return _c
}

func (_c *WiFiHandleInterfacesCall) RunAndReturn(run func() ([]*wifi.Interface, error)) *WiFiHandleInterfacesCall {
	_c.Call.Return(run)

	return _c
}

func NewWiFiHandle(t interface {
	mock.TestingT
	Cleanup(fn func())
},
) *WiFiHandle {
	mock := &WiFiHandle{}
	mock.Mock.Test(t)

	t.Cleanup(func() { mock.AssertExpectations(t) })

	return mock
}
