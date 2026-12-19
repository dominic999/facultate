package main

import (
	"bufio"
	_ "errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)





func main(){

	my_scanner := bufio.NewReader(os.Stdin)
	str, _, _ := my_scanner.ReadLine()
	fields := strings.Fields(string(str))
	no_clients, _ :=  strconv.Atoi(fields[0])
	no_commands, _ := strconv.Atoi(fields[1])

	var clients []Client
	for i := 0; i < no_clients; i++ {
		client := Client{
			id: i,
			local_document: "",
			buffer: []Command{},
			channel: make(chan Command),
		}
		clients = append(clients, client)
	}

	var commands []Command
	for i:=0; i < no_commands; i++ {
		comm_string, _, _ := my_scanner.ReadLine()
		fields := strings.Fields(string(comm_string))
		name_command := fields[0]
		var id int
		var char byte
		var pos int
		if name_command == "INS"{
			char = byte(fields[3][0])
			id, _ = strconv.Atoi(fields[1])
			pos, _ = strconv.Atoi(fields[2])
		}else if name_command == "DEL"{
			id, _ = strconv.Atoi(fields[1])
			pos, _ = strconv.Atoi(fields[2])
			char = byte(0)
		}else if name_command == "SYNC"{
			id, pos, char = 0, 0, 0
		}else {
			id, _ = strconv.Atoi(fields[1])
			pos, char = 0, 0
		}
		command := NewCommand(id, name_command, pos, char)
		commands = append(commands, *command)
	}


	server := Server{
		document: "",
		commands: []Command{},
	}

	for _, command := range commands{
		if command.type_of_command == "SYNC"{
			Sync(clients, &server)
			continue
		}
		clients[command.id].ProcessCommand(command)
	}

	for _, client := range clients {
		fmt.Printf("%s\n", client.local_document)
	}




}
