package main

import (
	"fmt"
	"strings"
)

type Command struct{
	id int
	type_of_command string 
	position_of_command int 
	char_to_be_inserted byte 
}

func NewCommand(id int, type_of_command string, position_of_command int, char_to_be_inserted byte) *Command{

	command := &Command{
		id: id,
		type_of_command: type_of_command,
		position_of_command: position_of_command,
		char_to_be_inserted: char_to_be_inserted,
	}

	return command

}

func (c Command) String() string {
	return fmt.Sprintf("Command{id: %d, type: %s, pos: %d, char: %c}",
	c.id, c.type_of_command, c.position_of_command, c.char_to_be_inserted)
}


type Client struct{
	id int
	buffer []Command
	current_command Command
	local_document string
	channel chan Command
}

type Server struct{
	document string
	commands []Command
}

func applyCommand(doc string, com Command, type_of string) (string, bool) {
	idx := com.position_of_command

	switch com.type_of_command {
	case "INS":
		ch := string(com.char_to_be_inserted)
		if idx > len(doc) && type_of == "server"{
			spaces := idx - len(doc)
			ch =  strings.Repeat(" ", spaces) + string(com.char_to_be_inserted)
		}
		return doc[:idx] + ch + doc[idx:], true
	case "DEL":
		return doc[:idx] + doc[idx+1:], true
	case "READ":
		fmt.Printf("READ: %s\n", doc)
		return doc, false
	default:
		return doc, false
	}
}


func (client *Client) ProcessCommand(com Command){

	doc := client.local_document

	new_doc, modified := applyCommand(doc, com, "client")
	client.local_document = new_doc
	if modified {
		client.buffer = append(client.buffer, com)
	}


}

func (server *Server) ProcessCommand(com Command){
	server.document, _ = applyCommand(server.document, com, "server")
}

func Sync(nodes []Client, server *Server){

	fmt.Println("Sunt in sync")
	fmt.Println("Acestea sunt documentele si bufferele pe care le am in noduri")

	for idx, nod := range nodes {
		fmt.Printf("Nodul %d are: %s\n", idx, nod.local_document)
		for idx_c, cmd := range nod.buffer {
			fmt.Printf("Comanda %d a nodului %d: %v\n", idx_c, idx, cmd)
		}
		fmt.Println()
	}



	for i, node := range nodes{
		for _, command := range node.buffer{
			server.ProcessCommand(command)
			for idx, other_node := range nodes {
				if other_node.id == node.id {
					continue
				}
				nodes[idx].CalculateNewCommandsClient(&command)
				if len(nodes[i].buffer) > 0{
					nodes[i].buffer = nodes[i].buffer[1:]
				}
			}
		}
		
	}

}


func (c *Client)CalculateNewCommandsClient(received_command *Command){

	fmt.Printf("Am inceput sa calculez noile comenzi pentru clientul %d si comanda %v\n", c.id, received_command)
	fmt.Printf("Acest cliend %d, are %d comenzi\n", c.id, len(c.buffer))


	var new_buffer []Command
	new_index := received_command.position_of_command
	initial_index := new_index

	// Prima oara parcurg bufferul clientului si aplic modificarile pe comanda primita de la server
	// apoi aplic modificarile pe comenzile din buffer
	for _, current_command := range c.buffer {

		// aici modific comanda pe care o va efectua clientul
		// asta inseamna ca e un insert
		if current_command.type_of_command == "INS" {
			if current_command.position_of_command < 
				received_command.position_of_command{
					new_index++
			}
		} else if current_command.type_of_command == "DEL"{
			if current_command.position_of_command < 
				received_command.position_of_command{
				new_index--
			} 
		}

		//aici modific comenzile pe care clientul le va trimita catre server
		// daca este un insert
		if received_command.type_of_command == "INS"{
			if received_command.position_of_command <
				current_command.position_of_command{
				current_command.position_of_command += 1
			}
		}else if received_command.type_of_command == "DEL"{
			if received_command.position_of_command <
				current_command.position_of_command{
				current_command.position_of_command -= 1
			}
		}
		new_buffer = append(new_buffer, current_command)
		
	}

	c.buffer = new_buffer
	received_command.position_of_command = new_index
	fmt.Printf("Comanda modificata este: %v\n", received_command)
	fmt.Printf("Clientul avea documentul: %s, iar acum are ", c.local_document)
	c.ProcessCommand(*received_command)
	received_command.position_of_command = initial_index
	c.buffer = c.buffer[:len(c.buffer)-1]
	fmt.Printf("documentul: %s\n", c.local_document)
	fmt.Println()

}
