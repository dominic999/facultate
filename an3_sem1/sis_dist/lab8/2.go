package main

import (
	"bufio"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
)

type Message struct {
	Tip       string
	Valoare   int
	Raspuns   chan int
	Confirmat chan struct{}
}

func nodLocalWrite(id int, canale []chan Message, principal *atomic.Int64, wg *sync.WaitGroup) {
	defer wg.Done()
	valoare := 0

	for mesaj := range canale[id] {
		switch mesaj.Tip {
		case "R":
			mesaj.Raspuns <- valoare
		case "W":
			vechi := int(principal.Load())
			if id != vechi {
				transfer := make(chan int)
				canale[vechi] <- Message{Tip: "TRANSFER", Raspuns: transfer}
				valoare = <-transfer
				principal.Store(int64(id))
			}
			valoare = mesaj.Valoare
			mesaj.Confirmat <- struct{}{}
		case "TRANSFER":
			mesaj.Raspuns <- valoare
		case "SYNC":
			confirmari := make(chan struct{}, len(canale)-1)
			for i := range canale {
				if i != id {
					canale[i] <- Message{Tip: "UPDATE", Valoare: valoare, Confirmat: confirmari}
				}
			}
			for i := 1; i < len(canale); i++ {
				<-confirmari
			}
			mesaj.Confirmat <- struct{}{}
		case "UPDATE":
			valoare = mesaj.Valoare
			mesaj.Confirmat <- struct{}{}
		}
	}
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n, m int
	if _, err := fmt.Fscan(in, &n, &m); err != nil || n < 1 || m < 0 {
		fmt.Fprintln(os.Stderr, "Numarul de noduri sau de comenzi este invalid.")
		os.Exit(1)
	}

	canale := make([]chan Message, n)
	var principal atomic.Int64
	var wg sync.WaitGroup
	wg.Add(n)
	for i := range canale {
		canale[i] = make(chan Message)
	}
	for i := range canale {
		go nodLocalWrite(i, canale, &principal, &wg)
	}

	for i := 0; i < m; i++ {
		var operatie string
		if _, err := fmt.Fscan(in, &operatie); err != nil {
			fmt.Fprintf(os.Stderr, "Comanda invalida la linia %d.\n", i+2)
			os.Exit(1)
		}

		if operatie == "SYNC" {
			confirmat := make(chan struct{})
			canale[principal.Load()] <- Message{Tip: "SYNC", Confirmat: confirmat}
			<-confirmat
			continue
		}

		var id int
		if _, err := fmt.Fscan(in, &id); err != nil || id < 0 || id >= n || (operatie != "R" && operatie != "W") {
			fmt.Fprintf(os.Stderr, "Comanda invalida la linia %d.\n", i+2)
			os.Exit(1)
		}

		if operatie == "R" {
			raspuns := make(chan int)
			canale[id] <- Message{Tip: "R", Raspuns: raspuns}
			fmt.Fprintln(out, <-raspuns)
			continue
		}

		var valoare int
		if _, err := fmt.Fscan(in, &valoare); err != nil {
			fmt.Fprintf(os.Stderr, "Valoare invalida la linia %d.\n", i+2)
			os.Exit(1)
		}
		confirmat := make(chan struct{})
		canale[id] <- Message{Tip: "W", Valoare: valoare, Confirmat: confirmat}
		<-confirmat
	}

	for _, canal := range canale {
		close(canal)
	}
	wg.Wait()
}
