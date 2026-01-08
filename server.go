package main 


import (
	"bufio"
	"fmt" 
	"log"
	"net"
)

func startServer(address string)  {
	ln ,err:= net.Listen("tcp" , address)
	if err!= nil {
		log.Fatal (err)
	}
	defer ln.Close()

	for {

		conn ,  err := ln.Accept()
		if err!= nil {
			log.Fatal(err) 
		}

       go handleConnnection(conn)

	}
}

func  handleConnnection  ( conn net.Conn){
	defer conn.Close()

	reader := bufio.NewReader(conn)
	msg ,err:= reader .ReadString('\n')
	if err!= nil {
		log.Fatal(err)
		return 
	}
    response  := fmt.Sprintf("ACK:= %s" , msg)
    conn.Write([]byte(response))

}