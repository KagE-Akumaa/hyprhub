package main

import (
	"fmt"
	"hyprhub/internal/app"
)

func main() {

	application, err := app.NewApplication()

	if err != nil {
		fmt.Println(err)
		return
	}

	if err := application.Run(); err != nil {
		fmt.Println(err)
		return
	}

}
