package main

import (
	"fmt"
	"net"

	"github.com/eterline/deb-motd/internal/motd"
)

func netIfaces() []motd.NetIface {

	var ifaces []motd.NetIface

	ifs, err := net.Interfaces()
	if err != nil {
		return ifaces
	}

	for _, iface := range ifs {

		info := motd.NetIface{
			Name: iface.Name,
			MAC:  iface.HardwareAddr.String(),
			MTU:  iface.MTU,
		}

		addrs, err := iface.Addrs()
		if err == nil && len(addrs) > 0 {
			for _, addr := range addrs {
				info := info
				info.Addr = addr.String()
				ifaces = append(ifaces, info)
			}
		} else {
			ifaces = append(ifaces, info)
		}

	}

	return ifaces
}

func main() {
	fmt.Println(netIfaces())
}
