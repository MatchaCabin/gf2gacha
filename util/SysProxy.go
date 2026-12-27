package util

import (
	"fmt"

	"github.com/pkg/errors"
	"golang.org/x/sys/windows/registry"
)

var (
	originProxyServer string
	originProxyEnable uint32
	isProxyChanged    bool //是否修改过系统代理，未修改过时不能还原，否则会清空用户自己的代理设置
)

func EnableSysProxy(port int) error {
	if isProxyChanged {
		return nil
	}

	key, err := registry.OpenKey(
		registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		registry.ALL_ACCESS,
	)
	if err != nil {
		return err
	}
	defer key.Close()

	proxyServer, _, err := key.GetStringValue("ProxyServer")
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	proxyEnable, _, err := key.GetIntegerValue("ProxyEnable")
	if err != nil {
		return err
	}
	originProxyServer = proxyServer
	originProxyEnable = uint32(proxyEnable)

	isProxyChanged = true
	if err := key.SetStringValue("ProxyServer", fmt.Sprintf("127.0.0.1:%d", port)); err != nil {
		return err
	}

	if err := key.SetDWordValue("ProxyEnable", 1); err != nil {
		return err
	}

	return nil
}

func DisableSysProxy() error {
	if !isProxyChanged {
		return nil
	}

	key, err := registry.OpenKey(
		registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		registry.ALL_ACCESS,
	)
	if err != nil {
		return err
	}
	defer key.Close()

	if err := key.SetStringValue("ProxyServer", originProxyServer); err != nil {
		return err
	}

	if err := key.SetDWordValue("ProxyEnable", originProxyEnable); err != nil {
		return err
	}
	isProxyChanged = false

	return nil
}
