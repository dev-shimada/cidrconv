package cmd

import (
	"net"
	"reflect"
	"testing"
)

func TestIpToUint32(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want uint32
	}{
		{
			name: "192.168.1.1",
			ip:   "192.168.1.1",
			want: 3232235777,
		},
		{
			name: "10.0.0.0",
			ip:   "10.0.0.0",
			want: 167772160,
		},
		{
			name: "255.255.255.255",
			ip:   "255.255.255.255",
			want: 4294967295,
		},
		{
			name: "0.0.0.0",
			ip:   "0.0.0.0",
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip := net.ParseIP(tt.ip).To4()
			if got := ipToUint32(ip); got != tt.want {
				t.Errorf("ipToUint32() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUint32ToIP(t *testing.T) {
	tests := []struct {
		name string
		n    uint32
		want string
	}{
		{
			name: "3232235777",
			n:    3232235777,
			want: "192.168.1.1",
		},
		{
			name: "167772160",
			n:    167772160,
			want: "10.0.0.0",
		},
		{
			name: "4294967295",
			n:    4294967295,
			want: "255.255.255.255",
		},
		{
			name: "0",
			n:    0,
			want: "0.0.0.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := uint32ToIP(tt.n).String(); got != tt.want {
				t.Errorf("uint32ToIP() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRangeToCIDRs(t *testing.T) {
	tests := []struct {
		name  string
		start string
		end   string
		want  []string
	}{
		{
			name:  "single /32",
			start: "192.168.1.1",
			end:   "192.168.1.1",
			want:  []string{"192.168.1.1/32"},
		},
		{
			name:  "simple /24",
			start: "192.168.1.0",
			end:   "192.168.1.255",
			want:  []string{"192.168.1.0/24"},
		},
		{
			name:  "simple /30",
			start: "10.0.0.0",
			end:   "10.0.0.3",
			want:  []string{"10.0.0.0/30"},
		},
		{
			name:  "simple /28",
			start: "10.0.0.0",
			end:   "10.0.0.15",
			want:  []string{"10.0.0.0/28"},
		},
		{
			name:  "multiple CIDRs",
			start: "192.168.1.0",
			end:   "192.168.1.127",
			want:  []string{"192.168.1.0/25"},
		},
		{
			name:  "non-aligned range",
			start: "192.168.1.1",
			end:   "192.168.1.10",
			want:  []string{"192.168.1.1/32", "192.168.1.2/31", "192.168.1.4/30", "192.168.1.8/31", "192.168.1.10/32"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := net.ParseIP(tt.start).To4()
			end := net.ParseIP(tt.end).To4()
			got := rangeToCIDRs(start, end)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("rangeToCIDRs() = %v, want %v", got, tt.want)
			}
		})
	}
}
