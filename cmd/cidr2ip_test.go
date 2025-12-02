package cmd

import (
	"net"
	"testing"
)

func TestInc(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want string
	}{
		{
			name: "simple increment",
			ip:   "192.168.1.1",
			want: "192.168.1.2",
		},
		{
			name: "rollover in last octet",
			ip:   "192.168.1.255",
			want: "192.168.2.0",
		},
		{
			name: "rollover in third octet",
			ip:   "192.168.255.255",
			want: "192.169.0.0",
		},
		{
			name: "rollover in second octet",
			ip:   "192.255.255.255",
			want: "193.0.0.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip := net.ParseIP(tt.ip).To4()
			inc(ip)
			if got := ip.String(); got != tt.want {
				t.Errorf("inc() resulted in %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPrintIPRange(t *testing.T) {
	tests := []struct {
		name string
		cidr string
	}{
		{
			name: "class C network",
			cidr: "192.168.1.0/24",
		},
		{
			name: "small network",
			cidr: "10.0.0.0/30",
		},
		{
			name: "class B network",
			cidr: "172.16.0.0/16",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip, ipnet, err := net.ParseCIDR(tt.cidr)
			if err != nil {
				t.Fatalf("Failed to parse CIDR: %v", err)
			}

			firstIP := ipnet.IP
			lastIP := make(net.IP, len(firstIP))
			copy(lastIP, firstIP)

			for i := range lastIP {
				lastIP[i] |= ^ipnet.Mask[i]
			}

			if !ipnet.Contains(firstIP) {
				t.Errorf("Network does not contain first IP")
			}
			if !ipnet.Contains(lastIP) {
				t.Errorf("Network does not contain last IP")
			}

			_ = ip
		})
	}
}

func TestPrintAllIPs(t *testing.T) {
	tests := []struct {
		name      string
		cidr      string
		wantCount int
	}{
		{
			name:      "single IP /32",
			cidr:      "192.168.1.1/32",
			wantCount: 1,
		},
		{
			name:      "four IPs /30",
			cidr:      "10.0.0.0/30",
			wantCount: 4,
		},
		{
			name:      "sixteen IPs /28",
			cidr:      "172.16.0.0/28",
			wantCount: 16,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ipnet, err := net.ParseCIDR(tt.cidr)
			if err != nil {
				t.Fatalf("Failed to parse CIDR: %v", err)
			}

			ip := make(net.IP, len(ipnet.IP))
			copy(ip, ipnet.IP)

			count := 0
			for ipnet.Contains(ip) {
				count++
				inc(ip)
			}

			if count != tt.wantCount {
				t.Errorf("Expected %d IPs, got %d", tt.wantCount, count)
			}
		})
	}
}
