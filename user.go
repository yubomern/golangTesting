package main 
import (
	"time"
	"errors"
	"strings"
	"fmt"
)
type User struct  {
	ID int 
	Username string 
	Email  string  
	CreatedAt time.Time  
}



type Database  struct {
	Connection string 
}


type UserService interface {
	CreateUser (u User) error 
	GetUser (id int) (User ,error)
}

type DataBase interface {
	Connect ()error 
	Query (query string) ([]byte ,error)
}


func (u *user) Validate() error {
	if  u.Username =="" {
		return errors.New ("name is required ")
	}
	if !strings.Contains(u.Email,"@") {
		return errors.New ("Email invalid")
	}
	return nil 



}

func (db *Database)  Connect  () error {
	fmt.Println ("connected database" , db.Connection)
	return nil 
}