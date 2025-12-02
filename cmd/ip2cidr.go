package cmd

import (
	"fmt"
	"net"
	"os"

	"github.com/spf13/cobra"
)

var ip2cidrCmd = &cobra.Command{
	Use:   "ip2cidr [START_IP] [END_IP]",
	Short: "Convert IP range to CIDR notation",
	Long:  `Convert an IP address range (e.g., 192.168.1.0 192.168.1.255) to CIDR notation.`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		startIP := net.ParseIP(args[0])
		endIP := net.ParseIP(args[1])

		if startIP == nil {
			fmt.Fprintf(os.Stderr, "Error: Invalid start IP address: %s\n", args[0])
			os.Exit(1)
		}

		if endIP == nil {
			fmt.Fprintf(os.Stderr, "Error: Invalid end IP address: %s\n", args[1])
			os.Exit(1)
		}

		if startIP.To4() == nil || endIP.To4() == nil {
			fmt.Fprintf(os.Stderr, "Error: Only IPv4 addresses are supported\n")
			os.Exit(1)
		}

		cidrs := rangeToCIDRs(startIP.To4(), endIP.To4())
		for _, cidr := range cidrs {
			fmt.Println(cidr)
		}
	},
}

func init() {
	rootCmd.AddCommand(ip2cidrCmd)
}

func rangeToCIDRs(start, end net.IP) []string {
	var cidrs []string

	startInt := ipToUint32(start)
	endInt := ipToUint32(end)

	for startInt <= endInt {
		maxBits := uint(0)

		for i := uint(1); i <= 32; i++ {
			blockSize := uint32(1) << i

			if (startInt & (blockSize - 1)) != 0 {
				break
			}

			if startInt+blockSize-1 > endInt {
				break
			}

			maxBits = i
		}

		prefixLen := 32 - maxBits
		cidr := fmt.Sprintf("%s/%d", uint32ToIP(startInt).String(), prefixLen)
		cidrs = append(cidrs, cidr)

		blockSize := uint32(1) << maxBits
		startInt += blockSize

		if startInt == 0 {
			break
		}
	}

	return cidrs
}

func ipToUint32(ip net.IP) uint32 {
	ip = ip.To4()
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}

func uint32ToIP(n uint32) net.IP {
	return net.IPv4(byte(n>>24), byte(n>>16), byte(n>>8), byte(n))
}
