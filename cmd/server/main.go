package main

import (
	"fmt"

	"example.com/Golang"
)

func main() {
	var website string
	fmt.Print("What website do you want to visit?: ")
	fmt.Scanln(&website)
	fmt.Println("You entered:", website)

	// routing
	api := Golang.Api{}
	var url = api.StringBuilder(website)
	soup, err := api.Get(url)
	if err != nil {
		fmt.Println(err)
		return
	}
	// gets soupified version of website, clean up and return
	fmt.Println(soup)
}
