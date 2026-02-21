package validate

import (
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
)

var macRegex = regexp.MustCompile(`^([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2}$`)

// Required checks that a value is non-empty.
func Required(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", name)
	}

	return nil
}

// MAC validates a MAC address in aa:bb:cc:dd:ee:ff format.
func MAC(value string) error {
	if !macRegex.MatchString(value) {
		return fmt.Errorf("invalid MAC address %q (expected aa:bb:cc:dd:ee:ff)", value)
	}

	return nil
}

// CIDR validates a CIDR notation string (e.g. 192.168.1.0/24).
func CIDR(value string) error {
	_, _, err := net.ParseCIDR(value)
	if err != nil {
		return fmt.Errorf("invalid CIDR %q: %w", value, err)
	}

	return nil
}

// Port validates a port number string (1-65535).
func Port(value string) error {
	n, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("invalid port %q: must be a number", value)
	}

	if n < 1 || n > 65535 {
		return fmt.Errorf("invalid port %d: must be 1-65535", n)
	}

	return nil
}

// PortOrRange validates a port or port range string (e.g. "80" or "8000-8080").
func PortOrRange(value string) error {
	parts := strings.SplitN(value, "-", 2)

	if err := Port(parts[0]); err != nil {
		return err
	}

	if len(parts) == 2 {
		if err := Port(parts[1]); err != nil {
			return err
		}

		lo, _ := strconv.Atoi(parts[0])
		hi, _ := strconv.Atoi(parts[1])

		if lo >= hi {
			return fmt.Errorf("invalid port range %q: start must be less than end", value)
		}
	}

	return nil
}

// IP validates an IP address string.
func IP(value string) error {
	if net.ParseIP(value) == nil {
		return fmt.Errorf("invalid IP address %q", value)
	}

	return nil
}
