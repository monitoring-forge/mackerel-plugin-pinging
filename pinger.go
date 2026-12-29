package main

import (
	"fmt"
	"net"

	ping "github.com/digineo/go-ping"
)

func resolveIPAddrAndPinger(addr string) (*net.IPAddr, *ping.Pinger, error) {
	r, err := net.ResolveIPAddr("ip", addr)
	if err != nil {
		return nil, nil, err
	}

	var bind4, bind6 string
	if r.IP.To4() != nil {
		bind4 = "0.0.0.0"
	} else {
		bind6 = "::"
	}

	pinger, udpErr := ping.NewUDP(bind4, bind6)
	if udpErr != nil {
		// Fall back to raw ICMP when datagram sockets are unavailable.
		pinger, err = ping.New(bind4, bind6)
		if err != nil {
			return r, nil, fmt.Errorf("ICMP datagram: %w, raw: %w", udpErr, err)
		}
	}
	return r, pinger, nil
}
