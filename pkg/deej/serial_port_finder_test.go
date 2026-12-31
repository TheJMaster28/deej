package deej

import (
	"errors"
	"os"
	"testing"

	"go.bug.st/serial/enumerator"
)

func TestFindPortsByDeviceID(t *testing.T) {
	ports := []*enumerator.PortDetails{
		{Name: "COM4"}, // e.g. bluetooth, has no USB identity
		{Name: "COM3", IsUSB: true, VID: "2341", PID: "8036"},
		{Name: "COM7", IsUSB: true, VID: "1A86", PID: "7523"},
		{Name: "COM9", IsUSB: true, VID: "1a86", PID: "7523"},
	}

	tests := []struct {
		name     string
		deviceID string
		want     []string
		wantErr  error
	}{
		{"single match", "2341:8036", []string{"COM3"}, nil},
		{"case-insensitive, multiple matches", "1a86:7523", []string{"COM7", "COM9"}, nil},
		{"surrounding whitespace", " 2341:8036 ", []string{"COM3"}, nil},
		{"same vendor, different product", "2341:0043", nil, os.ErrNotExist},
		{"missing product", "2341", nil, errInvalidDeviceID},
		{"not hex", "2341:80zz", nil, errInvalidDeviceID},
		{"port name", "COM3", nil, errInvalidDeviceID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := findPortsByDeviceID(ports, tt.deviceID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got error %v, want %v", err, tt.wantErr)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("got %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestConnectionInfoTarget(t *testing.T) {
	if got := (ConnectionInfo{COMPort: "COM4"}).Target(); got != "COM4" {
		t.Errorf("without device ID: got %q", got)
	}
	if got := (ConnectionInfo{COMPort: "COM4", DeviceID: "2341:8036"}).Target(); got != "device 2341:8036" {
		t.Errorf("with device ID: got %q", got)
	}
}
