package main 

import (
	"fmt"
	"os"
	
   ) 
func app_run() {
   fmt.Println ("hello  app")
}



func ReadFileContent (filename string  ) ([]byte ,  error){
	data  , err := os.ReadFile (filename) 
	if err != nil {
		return nil ,  err 

	}
	return data  , nil 
}

func Multiply (a,b  int ) int {
	i := a  + 1  
	return a * b  * i  
}




func Reverse (s string  ) string {

	runes  := []rune(s)
	for  i, j := 0 , len(runes) - 1  ;  i < j ; i, j = i+1  , j-1 {
		runes [i] ,  runes [j] = runes [j] ,  runes[i]
	}
	return string (runes)
}



func ReverseByte  ( s  string ) string {

	b:= []byte(s) 
	for i, j := 0 , len (b) -1 ;  i  < j ;  i , j = i + 1  ,  j -1 {
		b[i] ,  b[j] = b[j] ,  b[i] 
	}
	return string(b)

}



