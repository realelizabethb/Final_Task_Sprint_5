package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, str := range dataset {
		err := dp.Parse(str)
		if err != nil {
			log.Printf("error parsing str %q: %v", str, err)
			continue
		}
		infoStr, err := dp.ActionInfo()
		if err != nil {
			log.Printf("error forming information: %v", err)
			continue
		}
		fmt.Println(infoStr)
	}

}
