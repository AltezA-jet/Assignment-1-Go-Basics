package library

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)
func readLine(reader *bufio.Reader) string {
	for {
		line, err := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line != "" || err != nil {
			return line
		}
	}
}

func RunMenu(){
	lib := NewLibrary()
	reader := bufio.NewReader(os.Stdin)
	for{
		

		fmt.Println("1 Add, 2 Borrow, 3 Return, 4 List available, 0 Back")
		fmt.Print("> ")
		num, err := strconv.Atoi(readLine(reader))
		if err!= nil{
			fmt.Println("invalid input")
			continue
		}
		if num==1{
			fmt.Print("ID: ")
			id := readLine(reader)
			fmt.Print("Title: ")
			title := readLine(reader)
			fmt.Print("Author: ")
			author := readLine(reader)

			err :=lib.AddBook(Book{ID:id,Title: title, Author: author})
			if err !=nil{
				fmt.Println("ERROR :",err)
			} else {
				fmt.Println("Book added")
			}
		}else if num==2{
			fmt.Print("ID: ")
			id := readLine(reader)
			err := lib.BorrowBook(id)
			if err !=nil{
				fmt.Println("ERROR :",err)
			} else {
				fmt.Println("Book borrowed")
			}
		}else if num==3{
			fmt.Print("ID: ")
			id := readLine(reader)
			err := lib.ReturnBook(id)
			if err !=nil{
				fmt.Println("ERROR :",err)
			} else {
				fmt.Println("Book returned")
			}
		}else if num==4{
			for _, b := range lib.ListAvailableBooks(){
				fmt.Println(b.ID, b.Title, b.Author)
			}
		}else if num==0{
			return
		}else{
			fmt.Println("invalid input")
		}
	}
}