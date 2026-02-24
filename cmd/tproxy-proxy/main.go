package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"sync"

	tproxy "tproxy/pkg/go-tproxy"
)

var (
	flgLAddr = flag.String("L", ":443", "local address to listen on")
	flgLDev  = flag.String("l", "", "interface to listen on")
	flgRDev  = flag.String("r", "", "interface to forward to")
)

func main() {
	flag.Parse()

	laddr, err := net.ResolveTCPAddr("tcp", *flgLAddr)
	if err != nil {
		fmt.Println("failed to resolve tcp address:", *flgLAddr, "err:", err)
		return
	}

	ldevice := *flgLDev
	lis, err := tproxy.ListenTCPWithDevice(ldevice, "tcp", laddr)
	if err != nil {
		fmt.Println("failed to listen on", *flgLAddr, "err:", err)
		return
	}
	// defer lis.Close()

	if ldevice != "" {
		fmt.Println("listen on interface:", ldevice)
	}
	fmt.Println("listen on address:", laddr.String())

	for {
		conn, err := lis.Accept()
		if err != nil {
			return
		}

		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()

	fmt.Println("remote addr:", conn.RemoteAddr())
	fmt.Println("local  addr:", conn.LocalAddr())

	rconn, err := conn.(*tproxy.Conn).DialOriginalDestination(*flgRDev)
	if err != nil {
		fmt.Println("failed to connect to remote addr, err:", err)
		return
	}
	defer rconn.Close()

	var wg sync.WaitGroup
	wg.Add(2)

	ioCopy := func(dst io.Writer, src io.Reader) {
		io.Copy(dst, src)
		wg.Done()
	}

	go ioCopy(rconn, conn)
	go ioCopy(conn, rconn)

	wg.Wait()
}
