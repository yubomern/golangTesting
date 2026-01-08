package main 


import (
	"fmt"
	"flag"
	"log"
)


func main () {


	host:= flag.String("host" ,  "127.0.0.1" , "server host")
	port := flag.String("port" , "9000" ,  "server port")

	flag.Parse()

	addr := *host + ":" + *port
	log.Println("starting  on " ,  addr)
	fmt.Println("hello  from  "  + addr) 
	r:= Rectangle {Width: 3 , Height :4}
	c := Circle  {Radius:5}
	mesure(r)
	mesure(c)

	startServer (addr)
	
 }