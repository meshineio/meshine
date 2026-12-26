package common

import (
	"net/url"
	"os"
	"strings"
)

// cloudURL is the default cloud router. Self-hosted builds override it with
// -ldflags "-X github.com/xconnio/deskconn/internal/common.cloudURL=xconn://host:port".
var cloudURL = "xconn://api.deskconn.com" //nolint:gochecknoglobals // set at build time via -ldflags

// CloudURL is the cloud router's URL. An xconn:// URL, the default for one without a scheme,
// connects over QUIC, or over yamux on TCP where UDP is blocked.
func CloudURL() string {
	address := cloudURL
	if v, ok := os.LookupEnv("DESKCONN_CLOUD_URL"); ok {
		address = v
	}
	if !strings.Contains(address, "://") {
		address = "xconn://" + address
	}
	return address
}

// CloudHost is the host of CloudURL, without its port.
func CloudHost() (string, error) {
	u, err := url.Parse(CloudURL())
	if err != nil {
		return "", err
	}
	return u.Hostname(), nil
}
