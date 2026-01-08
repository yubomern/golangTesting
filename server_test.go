package main 


import (
	"net"
	"testing" 
	"time"
)


func TestServerResponse (t *testing.T) {
	  go startServer ("127.0.0.1:9000")
	  time.Sleep(time.Millisecond  * 100)

	  conn , err  :=   net.Dial ("tcp"  , "127.0.0.1:9000")
	  if err!= nil {
	  	t.Fatal(err)
	  }

	  defer conn.Close()

	  conn.Write([]byte("hello\n"))
	  buf := make([]byte ,  64)
	  n, _ := conn.Read(buf)
	  if string (buf[:n]) != "ACK:= hello\n" {
	  	 t.Fatalf ("unexcepedt respose  %s" ,  string(buf[:n]))
	  }
}