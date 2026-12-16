package main

import (
	"fmt"

	// "github.com/AltezA-jet/Assignment-1-Go-Basics/bank"
	// "github.com/AltezA-jet/Assignment-1-Go-Basics/company"
	"github.com/AltezA-jet/Assignment-1-Go-Basics/library"
	// "github.com/AltezA-jet/Assignment-1-Go-Basics/shapes"
)

func main(){

	for{
		var num int

		fmt.Println("1 - Library, 2 - Shapes, 3 - Company, 4 - Bank, 0 - Exit")
		fmt.Print("> ")
		fmt.Scan(&num)
		if num==1{
			library.RunMenu()
		// }else if num==2{
		// 	// shapes.RunMenu()
		// }else if num==3{
		// 	// company.RunMenu()
		// }else if num==4{
		// 	// bank.RunMenu()
		// }else if num==0{
		// 	return
		}else{
			fmt.Println("invalid input")
		}
	}
}
