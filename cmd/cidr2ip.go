package cmd

import (
	"fmt"
	"net"
	"os"

	"github.com/spf13/cobra"
)

var listAll bool

var cidr2ipCmd = &cobra.Command{
	Use:   "cidr2ip [CIDR]",
	Short: "Convert CIDR notation to IP addresses",
	Long:  `Convert CIDR notation (e.g., 192.168.1.0/24) to IP range or list of IP addresses.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cidr := args[0]

		ip, ipnet, err := net.ParseCIDR(cidr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing CIDR: %v\n", err)
			os.Exit(1)
		}

		if listAll {
			printAllIPs(ipnet)
		} else {
			printIPRange(ip, ipnet)
		}
	},
}

func init() {
	rootCmd.AddCommand(cidr2ipCmd)
	cidr2ipCmd.Flags().BoolVarP(&listAll, "list", "l", false, "List all IP addresses in the range")
}

func printIPRange(ip net.IP, ipnet *net.IPNet) {
	firstIP := ipnet.IP
	lastIP := make(net.IP, len(firstIP))
	copy(lastIP, firstIP)

	for i := range lastIP {
		lastIP[i] |= ^ipnet.Mask[i]
	}

	fmt.Printf("Network: %s\n", ipnet.String())
	fmt.Printf("First IP: %s\n", firstIP.String())
	fmt.Printf("Last IP: %s\n", lastIP.String())

	ones, bits := ipnet.Mask.Size()
	totalIPs := uint64(1) << uint(bits-ones)
	fmt.Printf("Total IPs: %d\n", totalIPs)
}

func printAllIPs(ipnet *net.IPNet) {
	ip := make(net.IP, len(ipnet.IP))
	copy(ip, ipnet.IP)

	for ipnet.Contains(ip) {
		fmt.Println(ip.String())
		inc(ip)
	}
}

func inc(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}
