package main

import (
    "fmt"
    "net/rpc"

    "ifpb/remotelist/pkg"
)

func main() {
    client, err := rpc.Dial("tcp", "localhost:5000")
    if err != nil {
        fmt.Println("Erro ao conectar:", err)
        return
    }
    defer client.Close()

    var replyBool bool
    var replyInt int

    client.Call("RemoteListManager.Append", remotelist.AppendArgs{ListID: 1, Value: 10}, &replyBool)
    client.Call("RemoteListManager.Append", remotelist.AppendArgs{ListID: 1, Value: 20}, &replyBool)
    client.Call("RemoteListManager.Append", remotelist.AppendArgs{ListID: 1, Value: 30}, &replyBool)
    client.Call("RemoteListManager.Append", remotelist.AppendArgs{ListID: 1, Value: 40}, &replyBool)
    client.Call("RemoteListManager.Append", remotelist.AppendArgs{ListID: 1, Value: 50}, &replyBool)

    client.Call("RemoteListManager.Size", 1, &replyInt)
    fmt.Println("Tamanho da lista:", replyInt)

    client.Call("RemoteListManager.Remove", 1, &replyInt)
    fmt.Println("Elemento retirado:", replyInt)

    client.Call("RemoteListManager.Remove", 1, &replyInt)
    fmt.Println("Elemento retirado:", replyInt)

    client.Call("RemoteListManager.Get", remotelist.GetArgs{ListID: 1, Index: 1}, &replyInt)
    fmt.Println("Elemento no índice 1:", replyInt)

    client.Call("RemoteListManager.Append", remotelist.AppendArgs{ListID: 2, Value: 100}, &replyBool)
    client.Call("RemoteListManager.Append", remotelist.AppendArgs{ListID: 2, Value: 200}, &replyBool)
    client.Call("RemoteListManager.Append", remotelist.AppendArgs{ListID: 2, Value: 300}, &replyBool)
    client.Call("RemoteListManager.Append", remotelist.AppendArgs{ListID: 2, Value: 400}, &replyBool)
    client.Call("RemoteListManager.Append", remotelist.AppendArgs{ListID: 2, Value: 500}, &replyBool)

    client.Call("RemoteListManager.Size", 2, &replyInt)
    fmt.Println("Tamanho da lista:", replyInt)

    client.Call("RemoteListManager.Remove", 2, &replyInt)
    fmt.Println("Elemento retirado:", replyInt)

    client.Call("RemoteListManager.Remove", 2, &replyInt)
    fmt.Println("Elemento retirado:", replyInt)

    client.Call("RemoteListManager.Get", remotelist.GetArgs{ListID: 2, Index: 2}, &replyInt)
    fmt.Println("Elemento no índice 2:", replyInt)
}