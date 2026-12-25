// Package net is Geer's net module.
package net

import (
	"net"
	"sort"
	"strconv"
	"sync"
	"time"

	"geer/rt"
)

const wait = 700 * time.Millisecond

func check(port int64) {
	if port < 1 || port > 65535 {
		rt.Fail("bad-port", port)
	}
}

func open(host string, port int64) bool {
	c, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.FormatInt(port, 10)), wait)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

func IsOpen(host string, port int64) bool {
	check(port)
	rt.Flush()
	found := false
	rt.Wait(func() { found = open(host, port) })
	return found
}

// OpenPorts tries many ports at the same time.
func OpenPorts(host string, first, last int64) *rt.List[int64] {
	check(first)
	check(last)
	rt.Flush()
	found := []int64{}
	rt.Wait(func() { found = scan(host, first, last) })
	return &rt.List[int64]{V: found}
}

func scan(host string, first, last int64) []int64 {
	found := []int64{}
	var lock sync.Mutex
	var group sync.WaitGroup
	seats := make(chan bool, 200)
	for p := first; p <= last; p++ {
		group.Add(1)
		seats <- true
		go func(p int64) {
			defer group.Done()
			if open(host, p) {
				lock.Lock()
				found = append(found, p)
				lock.Unlock()
			}
			<-seats
		}(p)
	}
	group.Wait()
	sort.Slice(found, func(i, j int) bool { return found[i] < found[j] })
	return found
}

func Lookup(name string) *rt.List[string] {
	var ips []string
	var err error
	rt.Wait(func() { ips, err = net.LookupHost(name) })
	if err != nil {
		rt.Fail("net-lookup", rt.ShowIn(name))
	}
	return &rt.List[string]{V: ips}
}

// MyIp is this computer's address on its own network. Nothing is sent.
func MyIp() string {
	c, err := net.Dial("udp", "192.0.2.1:9")
	if err != nil {
		return "127.0.0.1"
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP.String()
}
