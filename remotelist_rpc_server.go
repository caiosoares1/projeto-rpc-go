package main

import (
    "fmt"
    "net"
    "net/rpc"
    "os"
    "os/signal"
    "syscall"

    "ifpb/remotelist/pkg"
)

func main() {
    manager := remotelist.NewRemoteListManager()
    defer manager.Shutdown()

    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

    rpcs := rpc.NewServer()
    rpcs.Register(manager)

    listener, err := net.Listen("tcp", ":5000")
    if err != nil {
        fmt.Println("Erro ao escutar:", err)
        return
    }
    defer listener.Close()

    fmt.Println("Servidor iniciado na porta 5000")

    go func() {
        for {
            conn, err := listener.Accept()
            if err != nil {
                return
            }
            go func() {
                fmt.Println("Cliente conectado:", conn.RemoteAddr())
                rpcs.ServeConn(conn)
                fmt.Println("Cliente desconectado:", conn.RemoteAddr())
            }()
        }
    }()

    <-sigChan
    fmt.Println("Encerrando servidor...")
    listener.Close()
}