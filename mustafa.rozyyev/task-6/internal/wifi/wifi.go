package wifi

import (
	"fmt"
	"net"

	"github.com/mdlayher/wifi"
)

type WiFiHandle interface {
	Interfaces() ([]*wifi.Interface, error)
}

type WiFiService struct {
	WiFi WiFiHandle
}

func New(wifi WiFiHandle) WiFiService {
	return WiFiService{WiFi: wifi}
}

func (service WiFiService) GetAddresses() ([]net.HardwareAddr, error) {
	if service.WiFi == nil {
		return nil, fmt.Errorf("getting interfaces: wifi handle is nil")
	}

	interfaces, err := service.WiFi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("getting interfaces: %w", err)
	}

	addrs := make([]net.HardwareAddr, 0, len(interfaces))

	for _, iface := range interfaces {
		if iface != nil {
			addrs = append(addrs, iface.HardwareAddr)
		}
	}

	return addrs, nil
}

func (service WiFiService) GetNames() ([]string, error) {
	if service.WiFi == nil {
		return nil, fmt.Errorf("getting interfaces: wifi handle is nil")
	}

	interfaces, err := service.WiFi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("getting interfaces: %w", err)
	}

	names := make([]string, 0, len(interfaces))

	for _, iface := range interfaces {
		if iface != nil {
			names = append(names, iface.Name)
		}
	}

	return names, nil
}
