package remotelist

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type RemoteListManager struct {
	mu               sync.Mutex
	lists            map[int][]int
	size             uint32
	logFile          *os.File
	logFilePath      string
	snapshotPath     string
	snapshotInterval time.Duration
	lastSnapshotTime time.Time
	stopSnapshotChan chan bool
	snapshotMutex    sync.Mutex
}

type AppendArgs struct {
	ListID int
	Value  int
}

type GetArgs struct {
	ListID int
	Index  int
}

func NewRemoteListManager() *RemoteListManager {
	fmt.Println("========================================")
	fmt.Println("  Inicializando RemoteListManager")
	fmt.Println("========================================")

	manager := &RemoteListManager{
		lists:            make(map[int][]int),
		logFilePath:      "remotelist_log.txt",
		snapshotPath:     "remotelist_data.json",
		snapshotInterval: 30 * time.Second,
		stopSnapshotChan: make(chan bool),
	}

	manager.recoverFromSnapshot()
	manager.recoverFromLog()
	manager.openLogFile()
	go manager.periodicSnapshot()

	fmt.Println("========================================")
	fmt.Println("  Sistema pronto para requisicoes")
	fmt.Println("========================================")

	return manager
}

func (rlm *RemoteListManager) Append(args AppendArgs, reply *bool) error {
	rlm.mu.Lock()
	defer rlm.mu.Unlock()

	rlm.lists[args.ListID] = append(rlm.lists[args.ListID], args.Value)
	rlm.size++

	fmt.Printf("[APPEND] Lista ID=%d | Valor adicionado: %d | Estado atual: %v\n",
		args.ListID, args.Value, rlm.lists[args.ListID])

	rlm.writeLogEntry("APPEND", args.ListID, args.Value)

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

	rlm.writeLogEntry("REMOVE", *list_id, *reply)

	return nil
}

func (rlm *RemoteListManager) Size(list_id *int, reply *int) error {
	rlm.mu.Lock()
	defer rlm.mu.Unlock()

	list, exists := rlm.lists[*list_id]
	if !exists {
		*reply = 0
		fmt.Printf("[SIZE]   Lista ID=%d | Tamanho: 0 (lista nao existe)\n", *list_id)
	} else {
		*reply = len(list)
		fmt.Printf("[SIZE]   Lista ID=%d | Tamanho: %d elementos\n", *list_id, *reply)
	}
	return nil
}

func (rlm *RemoteListManager) Get(args GetArgs, reply *int) error {
	rlm.mu.Lock()
	defer rlm.mu.Unlock()

	list, exists := rlm.lists[args.ListID]
	if !exists {
		fmt.Printf("[GET]    Lista ID=%d | ERRO: lista nao existe\n", args.ListID)
		return errors.New("lista nao existe")
	}

	if args.Index < 0 || args.Index >= len(list) {
		fmt.Printf("[GET]    Lista ID=%d | ERRO: indice %d fora do intervalo (0-%d)\n",
			args.ListID, args.Index, len(list)-1)
		return errors.New("index out of range")
	}

	*reply = list[args.Index]
	fmt.Printf("[GET]    Lista ID=%d | Indice: %d | Valor: %d\n",
		args.ListID, args.Index, *reply)
	return nil
}

func (rlm *RemoteListManager) openLogFile() error {
	file, err := os.OpenFile(rlm.logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("ERRO: Falha ao abrir arquivo de log: %v\n", err)
		return err
	}
	rlm.logFile = file
	fmt.Printf("Log: Arquivo '%s' aberto para escrita\n", rlm.logFilePath)
	return nil
}

func (rlm *RemoteListManager) writeLogEntry(operation string, listID int, value int) {
	if rlm.logFile == nil {
		return
	}

	var logLine string
	switch operation {
	case "APPEND":
		logLine = fmt.Sprintf("APPEND %d %d\n", listID, value)
	case "REMOVE":
		logLine = fmt.Sprintf("REMOVE %d\n", listID)
	}

	rlm.logFile.WriteString(logLine)
	rlm.logFile.Sync()
}

func (rlm *RemoteListManager) recoverFromSnapshot() error {
	data, err := os.ReadFile(rlm.snapshotPath)
	if err != nil {
		fmt.Printf("Snapshot: Nenhum snapshot anterior encontrado\n")
		return nil
	}

	err = json.Unmarshal(data, &rlm.lists)
	if err != nil {
		fmt.Printf("ERRO: Falha ao carregar snapshot: %v\n", err)
		return err
	}

	rlm.lastSnapshotTime = time.Now()
	fmt.Printf("Snapshot: Estado recuperado com sucesso\n")
	fmt.Printf("Snapshot: Listas carregadas: %v\n", rlm.lists)
	return nil
}

func (rlm *RemoteListManager) recoverFromLog() error {
	file, err := os.Open(rlm.logFilePath)
	if err != nil {
		fmt.Printf("Log: Nenhum log anterior encontrado\n")
		return nil
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	operationsCount := 0
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		op := parts[0]
		listID, _ := strconv.Atoi(parts[1])

		if op == "APPEND" && len(parts) == 3 {
			value, _ := strconv.Atoi(parts[2])
			rlm.lists[listID] = append(rlm.lists[listID], value)
			operationsCount++
		} else if op == "REMOVE" {
			if list, exists := rlm.lists[listID]; exists && len(list) > 0 {
				rlm.lists[listID] = list[:len(list)-1]
				operationsCount++
			}
		}
	}

	fmt.Printf("Log: %d operacoes reproduzidas do log\n", operationsCount)
	return nil
}

func (rlm *RemoteListManager) periodicSnapshot() {
	ticker := time.NewTicker(rlm.snapshotInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rlm.saveSnapshot()
		case <-rlm.stopSnapshotChan:
			fmt.Println("\n[SISTEMA] Goroutine de snapshot encerrada")
			return
		}
	}
}

func (rlm *RemoteListManager) saveSnapshot() error {
	rlm.snapshotMutex.Lock()
	defer rlm.snapshotMutex.Unlock()

	rlm.mu.Lock()
	defer rlm.mu.Unlock()

	fmt.Println("\n----------------------------------------")
	fmt.Println("  INICIANDO SNAPSHOT AUTOMATICO")
	fmt.Println("----------------------------------------")

	data, err := json.MarshalIndent(rlm.lists, "", "  ")
	if err != nil {
		fmt.Printf("ERRO: Falha ao serializar snapshot: %v\n", err)
		return err
	}

	err = os.WriteFile(rlm.snapshotPath, data, 0644)
	if err != nil {
		fmt.Printf("ERRO: Falha ao salvar snapshot: %v\n", err)
		return err
	}

	rlm.lastSnapshotTime = time.Now()
	fmt.Printf("Snapshot salvo: %s\n", rlm.lastSnapshotTime.Format("15:04:05"))
	fmt.Printf("Estado salvo: %v\n", rlm.lists)

	rlm.truncateLog()

	fmt.Println("----------------------------------------")
	return nil
}

func (rlm *RemoteListManager) truncateLog() error {
	err := os.Truncate(rlm.logFilePath, 0)
	if err != nil {
		fmt.Printf("ERRO: Falha ao truncar log: %v\n", err)
		return err
	}

	if rlm.logFile != nil {
		rlm.logFile.Close()
	}

	err = rlm.openLogFile()
	if err != nil {
		return err
	}

	fmt.Println("Log truncado apos snapshot")
	return nil
}

func (rlm *RemoteListManager) Shutdown() {
	fmt.Println("\n========================================")
	fmt.Println("  ENCERRANDO SISTEMA")
	fmt.Println("========================================")

	rlm.stopSnapshotChan <- true
	time.Sleep(1 * time.Second)

	fmt.Println("Salvando snapshot final...")
	rlm.saveSnapshot()

	rlm.mu.Lock()
	defer rlm.mu.Unlock()

	if rlm.logFile != nil {
		rlm.logFile.Close()
		fmt.Println("Arquivo de log fechado")
	}

	fmt.Println("========================================")
	fmt.Println("  SISTEMA ENCERRADO COM SUCESSO")
	fmt.Println("========================================")
}
