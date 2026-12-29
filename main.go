package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"sort"
	"time"
)

// 获取本机所有非回环 IPv4 地址
func getAllLocalIPv4() ([]string, error) {
	var ips []string
	seen := make(map[string]bool)

	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			default:
				continue
			}

			if ipv4 := ip.To4(); ipv4 != nil && !ip.IsLoopback() {
				ipStr := ipv4.String()
				if !seen[ipStr] {
					seen[ipStr] = true
					ips = append(ips, ipStr)
				}
			}
		}
	}

	return ips, nil
}

// 获取用于连接公网的出口 IP（通过连接 8.8.8.8:53）
func getOutboundIP() (string, error) {
	conn, err := net.DialTimeout("udp", "8.8.8.8:53", 5*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	if ip4 := localAddr.IP.To4(); ip4 != nil {
		return ip4.String(), nil
	}
	return "", fmt.Errorf("出口地址不是 IPv4")
}

var (
	version   = "dev"
	commit    = "none"
	buildTime = "unknown"
)

func main() {
	showVersion := flag.Bool("version", false, "show version info")
	flag.Parse()

	if *showVersion {
		fmt.Printf("version %s\n", version)
		// fmt.Printf("commit: %s\n", commit)
		// fmt.Printf("built at: %s\n", buildTime)
		os.Exit(0)
	}

	// 1. 获取所有本地 IPv4（非回环）
	allIPs, err := getAllLocalIPv4()
	if err != nil {
		fmt.Fprintf(os.Stderr, "获取本地 IP 失败: %v\n", err)
		os.Exit(1)
	}

	// 使用 map 去重
	ipSet := make(map[string]bool)
	for _, ip := range allIPs {
		ipSet[ip] = true
	}

	// 快速获取出口 IP（UDP 连接，毫秒级）
	if outboundIP, err := getOutboundIP(); err == nil && !ipSet[outboundIP] {
		ipSet[outboundIP] = true
	}

	// 转为切片并排序
	finalIPs := make([]string, 0, len(ipSet))
	for ip := range ipSet {
		finalIPs = append(finalIPs, ip)
	}
	sort.Strings(finalIPs)

	fmt.Println("🌐 本机所有 IPv4 地址:")
	for _, ip := range finalIPs {
		fmt.Printf("  %s\n", ip)
	}

}
