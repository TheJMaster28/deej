package deej

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"go.bug.st/serial/enumerator"
)

var errInvalidDeviceID = errors.New("invalid device ID, expected USB vendor and product IDs such as 2341:8036")

var deviceIDPattern = regexp.MustCompile(`^([0-9a-fA-F]{4}):([0-9a-fA-F]{4})$`)

// findPortsByDeviceID returns the names of all ports whose USB identity matches the given "VID:PID" device ID.
// if there aren't any, the returned error wraps os.ErrNotExist
func findPortsByDeviceID(ports []*enumerator.PortDetails, deviceID string) ([]string, error) {
	match := deviceIDPattern.FindStringSubmatch(strings.TrimSpace(deviceID))
	if match == nil {
		return nil, fmt.Errorf("%w (got %q)", errInvalidDeviceID, deviceID)
	}

	var names []string
	for _, port := range ports {
		if port.IsUSB && strings.EqualFold(port.VID, match[1]) && strings.EqualFold(port.PID, match[2]) {
			names = append(names, port.Name)
		}
	}

	if len(names) == 0 {
		return nil, fmt.Errorf("no serial port for device %s: %w", deviceID, os.ErrNotExist)
	}

	return names, nil
}

// resolvePortName determines which serial port to open. a device ID, if configured, always wins over the COM port
func (sio *SerialIO) resolvePortName(info ConnectionInfo) (string, error) {
	if info.DeviceID == "" {
		return info.COMPort, nil
	}

	ports, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return "", fmt.Errorf("list serial ports: %w", err)
	}

	names, err := findPortsByDeviceID(ports, info.DeviceID)
	if err != nil {
		return "", err
	}

	if len(names) > 1 {
		sio.logger.Warnw("Multiple serial ports match device ID, using the first one",
			"deviceID", info.DeviceID,
			"ports", names)
	}

	return names[0], nil
}
