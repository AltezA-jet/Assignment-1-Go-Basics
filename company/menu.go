package company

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
	comp := NewCompany()
	reader := bufio.NewReader(os.Stdin)
	for{
		fmt.Println("1 Add full time employeer, 2 Add part time employeer, 3 List available, 0 Back")
		fmt.Print("> ")
		num, err := strconv.Atoi(readLine(reader))
		if err!= nil{
			fmt.Println("ERROR: invalid input")
			continue
		}
		if num==1{
			fmt.Print("ID: ")
			id, err := strconv.ParseUint(readLine(reader), 10, 64)
			if err != nil {
				fmt.Println("ERROR: invalid id")
				continue
			}

			fmt.Print("Name: ")
			name := readLine(reader)

			fmt.Print("Salary: ")
			salary, err := strconv.ParseFloat(readLine(reader), 64)
			if err != nil {
				fmt.Println("ERROR: invalid salary")
				continue
			}

			employee := FullTimeEmployee{
				ID:            strconv.FormatUint(id, 10),
				Name:          name,
				MonthlySalary: salary,
			}

			err = comp.AddEmployee(id, employee)
			if err != nil {
				fmt.Println("ERROR:", err)
			} else {
				fmt.Println("employee added successfully")
			}
		}else if num==2{
			fmt.Print("ID: ")
			id, err := strconv.ParseUint(readLine(reader), 10, 64)
			if err != nil {
				fmt.Println("ERROR: invalid id")
				continue
			}

			fmt.Print("Name: ")
			name := readLine(reader)

			fmt.Print("Hourly Rate: ")
			hourlyrate, err := strconv.ParseFloat(readLine(reader), 64)
			if err != nil {
				fmt.Println("ERROR: invalid hourly rate")
				continue
			}

			fmt.Print("Hours worked: ")
			hours, err := strconv.ParseInt(readLine(reader), 10,64)
			if err != nil {
				fmt.Println("ERROR: invalid amount of hours")
				continue
			}

			employee := PartTimeEmployee{
				ID:            strconv.FormatUint(id, 10),
				Name:          name,
				HourlyRate: 	hourlyrate,
				HoursWorked:  int(hours),
			}

			err = comp.AddEmployee(id, employee)
			if err != nil {
				fmt.Println("ERROR:", err)
			} else {
				fmt.Println("employee added successfully")
			}
		}else if num == 3 {
			comp.ListEmployees()
		} else if num == 0 {
			return
		}
	}
}

