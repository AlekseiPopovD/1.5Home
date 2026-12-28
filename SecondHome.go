package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func counter(str string) int{
	count := 0
	needed := "аеёиоуыэюяАЕЁИОУЫЭЮЯ"
	for _, v := range str{
		if strings.ContainsRune(needed, v){
			count ++
		}
	}
	return count
}



func main() {
	var str string
	fmt.Print("Введите строку: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	str = scanner.Text()
	fmt.Println("Количество гласных букв:", counter(str))
}