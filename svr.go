package todolist

import (
	"net"
	"net/url"
	"strconv"
)

// Server configuration options.
type Server struct {
	address       url.URL
	launchBrowser bool // Automatically open browser during startup.
}

func NewServer(host string, port uint16, autoStartBrowser bool) *Server {
	return &Server{
		address: url.URL{
			Scheme: "http", // TODO upgrade to HTTPS.
			Host:   joinHostPort(host, port),
		},
		launchBrowser: autoStartBrowser,
	}
}

func joinHostPort(host string, port uint16) string {
	return net.JoinHostPort(host, strconv.Itoa(int(port)))
}
