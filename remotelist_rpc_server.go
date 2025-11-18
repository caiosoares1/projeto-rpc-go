package main

import (
	"fmt"
	"ifpb/remotelist/pkg"
	"net"
	"net/rpc"
)

func main() {
	manager := remotelist.NewRemoteListManager()
	rpcs := rpc.NewServer()
	rpcs.Register(manager)
	l, e := net.Listen("tcp", "[localhost]:5000")
	defer l.Close()
	if e != nil {
		fmt.Println("listen error:", e)
	}
	for {
		conn, err := l.Accept()
		if err == nil {
			go rpcs.ServeConn(conn)
		} else {
			break
		}
	}
}
