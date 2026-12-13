package actioninfo

import (
	"fmt"
	"log"
)

// DataParser одержит метод Parse, Action.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Println(err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}

		fmt.Println(info)
	}
}
