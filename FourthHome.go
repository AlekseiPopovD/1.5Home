package main

import (
	"bufio"
	"fmt"
	"os"
)

func RightForm(str string) string{
	CountOpen := 0
	CountClose := 0
	TotalTEXT := " закрывающиеся"
	for _, v := range str{
		if string(v) == "("{
			CountOpen++
		} else if string(v) == ")"{
			CountClose++
		}
	}
	if CountClose == CountOpen{
		fmt.Print("Скобки расставлены верно, ")
		fmt.Print(CountOpen)
		fmt.Print(" открывающиеся, ")
		fmt.Print(CountClose)
	} else {
		fmt.Print("Скобки расставлены неправильно, ")
		fmt.Print(CountOpen)
		fmt.Print(" открывающиеся, ")
		fmt.Print(CountClose)
	}
	return TotalTEXT
}


func main() {
	fmt.Print("Введите формулу: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	str := scanner.Text()
	fmt.Println(RightForm(str))

}