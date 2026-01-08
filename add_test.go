package main 

import (
	"testing"
	"fmt"
	
	)
 	
func TestMultiply(t * testing.T ) {

	result := Multiply (12,3) 
	if result != 468 {
		t.Errorf ("error   36 but  got  %d" ,  result )
	}
}


func IntMin (a , b int) int {
	if a < b {
		return a 
	}
	return b 
}


func TestIntMinBasic (t *testing.T) {
	ans:= IntMin(10,20)
	if ans != 10 {
		t.Errorf(" IntMin (10,20) = %d  want  = 10 "  , ans)
	}

}

func TestIntMinDriven (t *testing.T) {
	var tests  = []struct  {
		a,b int  
		want  int
	} {
		{1,2,1},
		{-1,-2,-2} , 
		{0,1,0},
		{3,-3,-3},
		{0,0,0} , 
		{-2,2,-2},
	}
	for  _ , tt := range tests  {
		testname := fmt.Sprintf("%d , %d " ,  tt.a , tt.b )
		t.Run (testname ,  func (t*testing.T) {
			ans:= IntMin(tt.a ,tt.b) 
			if ans != tt.want {
				t.Errorf("error got %d want  %d" ,  ans ,  tt.want)
			}
		})

	}
}



func BenchmarkIntMin  (b *testing.B) {

	for b.Loop() {
		IntMin(1,2)
	}
}
func TestReadFileFunction (t *testing .T) {

	filename := "config.txt"
	data  ,err := ReadFileContent (filename) 
	if err!= nil {
		t.Errorf ("error  reading file  %s" , filename)
	}
	t.Logf("reading data  is  %s \n " , string (data))
	fmt.Println("data reading\n " ,  string(data))

}
func BenchmarkAdd(b * testing.B) {
    for b.Loop() {
    	Add(1,2)
    }
}

var  globalData  []byte 

func BenchmarkReadingFileContent (b *testing.B) {

	filename := "config.txt" 
	

	b.ResetTimer()


	for i := 0 ;  i < b.N ; i++ {

		d,err := ReadFileContent(filename)
		if err!= nil {
			b.Fatal (err) 
		}
		globalData = d 

	}
	

}
func TestRevers ( t * testing.T) {

	testcases :=  []struct {
		in string 
		want string
 	}  {
 		{"hello" ,  "olleh"}  ,
 		{" " ,  " "},
 		{"123456" , "654321"},
 	}
 	fmt.Println (testcases)

 	for  _ , tc := range testcases {
 		t.Run (tc.in,func(t * testing.T) {
 			got := Reverse(tc.in) 
 			fmt.Println(got)
 			fmt.Println(tc.want)
 			if got != tc.want {
 				t.Errorf ("error reverse function  in =  %s reverse = %s" , tc.in ,  tc.want  )
 			}
 		})
    }
}



func TestByteReverse  ( t * testing.T) {

	input:="coffee"
	want := "eeffoc"

	result:=  ReverseByte (input) 
    fmt.Println(result)
	t.Run(input  , func(t *testing.T) {
		if  result != want {
			t.Logf("error  revering string  %s to %s "  , input , want)
		}
	})
}
