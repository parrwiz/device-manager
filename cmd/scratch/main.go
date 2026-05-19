package main

import (
	"fmt"
	"net"
)

func main() {
	devices, err := OnlineDevices()
	if err != nil {
		fmt.Println("Error fetching devices:", err)
		return
	}
	for _, device := range devices {
		fmt.Printf("Name: %s\nIP: %s\nStatus: %s\n", device.Name, device.IP, device.Status)
	}
	/*
		fizzbuzz(2)
		fmt.Println(reverse("World"))
	*/
}

type Device struct {
	Name   string
	IP     string
	Status string
}

func OnlineDevices() ([]Device, error) {
	var devices []Device

	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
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
			}
			if ip == nil {
				continue
			}
			if ip.IsLoopback() {
				continue
			}
			ip = ip.To4()
			if ip == nil {
				continue
			}

			devices = append(devices, Device{
				Name: iface.Name, IP: ip.String(), Status: "online",
			})

		}
	}

	return devices, nil
}

// string reversal
func reverse(s string) string {
	reversed := ""
	for i := len(s) - 1; i >= 0; i-- {
		reversed += string(s[i])
	}
	return reversed

}

// Fizzbuzz
func fizzbuzz(n int) {
	if n%3 == 0 && n%5 == 0 {
		fmt.Println("FizzBuzz")
	} else if n%3 == 0 {
		fmt.Println("Fizz")

	} else if n%5 == 0 {
		fmt.Println("Buzz")
	} else {
		fmt.Println(n, " is neither")
	}
}
