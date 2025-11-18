package remotelist

import (
	"errors"
	"fmt"
	"sync"
)

type RemoteListManager struct {
	mu   sync.Mutex
	lists map[int][]int
	size uint32
}

type AppendArgs struct {
	ListID int
	Value  int
}

type GetArgs struct {
	ListID int
	Index int
}

func NewRemoteListManager() *RemoteListManager {
	return &RemoteListManager{
		lists: make(map[int][]int),
	}
}

func (rlm *RemoteListManager) Append(args AppendArgs, reply *bool) error {
	rlm.mu.Lock()
	defer rlm.mu.Unlock()

	rlm.lists[args.ListID] = append(rlm.lists[args.ListID], args.Value)
	fmt.Println(rlm.lists[args.ListID])
	rlm.size++
	*reply = true
	return nil
}

func (rlm *RemoteListManager) Remove(list_id *int, reply *int) error {
	rlm.mu.Lock()
	defer rlm.mu.Unlock()

	list, exists := rlm.lists[*list_id]
	if !exists || len(list) == 0 {
		return errors.New("empty list")
	}

	*reply = list[len(list)-1]
	rlm.lists[*list_id] = list[:len(list)-1]
	fmt.Println(rlm.lists[*list_id])
	return nil
}

func (rlm *RemoteListManager) Size(list_id *int, reply *int) error {
	rlm.mu.Lock()
	defer rlm.mu.Unlock()

	list, exists := rlm.lists[*list_id]
	if !exists {
		*reply = 0
	} else {
		*reply = len(list)
	}
	return nil
}

func (rlm *RemoteListManager) Get(args GetArgs, reply *int) error {
	rlm.mu.Lock()
	defer rlm.mu.Unlock()

	list, exists := rlm.lists[args.ListID]
	if !exists || args.Index < 0 || args.Index >= len(list) {
		return errors.New("index out of range")
	}

	*reply = list[args.Index]
	return nil
}