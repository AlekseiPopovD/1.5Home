package main

import (
	"fmt"
	"strings"
)


func capitalizeWords(str string) string{
	CapStr := ""
	str = strings.ToUpper(string(str[0])) + str[1:]
	Flag := false
	for _, v := range str{
		if string(v) == " "{
			Flag = true
			CapStr = CapStr + " "
			continue
		}
		if Flag == true{
			CapStr = CapStr + strings.ToUpper(string(v))
			Flag = false
		} else{
			CapStr = CapStr + string(v)
		}
	}
	return CapStr
}

func main() {
	str := "hello, world! And hello, my dear friend. Привет, мой дорогой друг)"
	fmt.Println(capitalizeWords(str))
}