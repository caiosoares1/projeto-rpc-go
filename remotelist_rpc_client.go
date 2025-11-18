package main

import (
    "fmt"
    "net/rpc"
    "ifpb/remotelist/pkg"
)

func main() {
    client, err := rpc.Dial("tcp", ":5000")
    if err != nil {
        fmt.Print("dialing:", err)
    }

    appendArgs1 := remotelist.AppendArgs{ListID: 1, Value: 10}
    var replyBool bool
    err = client.Call("RemoteListManager.Append", appendArgs1, &replyBool)
    
    appendArgs2 := remotelist.AppendArgs{ListID: 1, Value: 20}
    err = client.Call("RemoteListManager.Append", appendArgs2, &replyBool)
    
    appendArgs3 := remotelist.AppendArgs{ListID: 1, Value: 30}
    err = client.Call("RemoteListManager.Append", appendArgs3, &replyBool)
    
    appendArgs4 := remotelist.AppendArgs{ListID: 1, Value: 40}
    err = client.Call("RemoteListManager.Append", appendArgs4, &replyBool)
    
    appendArgs5 := remotelist.AppendArgs{ListID: 1, Value: 50}
    err = client.Call("RemoteListManager.Append", appendArgs5, &replyBool)

    var size int
    err = client.Call("RemoteListManager.Size", 1, &size)
    if err != nil {
        fmt.Print("Error:", err)
    } else {
        fmt.Println("Tamanho da lista:", size)
    }

    var replyInt int
    err = client.Call("RemoteListManager.Remove", 1, &replyInt)
    if err != nil {
        fmt.Print("Error:", err)
    } else {
        fmt.Println("Elemento retirado:", replyInt)
    }

    err = client.Call("RemoteListManager.Remove", 1, &replyInt)
    if err != nil {
        fmt.Print("Error:", err)
    } else {
        fmt.Println("Elemento retirado:", replyInt)
    }

    getArgs := remotelist.GetArgs{ListID: 1, Index: 1}
    var element int
    err = client.Call("RemoteListManager.Get", getArgs, &element)
    if err != nil {
        fmt.Print("Error:", err)
    } else {
        fmt.Println("Elemento no índice 1:", element)
    }
}