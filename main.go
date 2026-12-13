package main

import (
	"fmt"
)

func main() {

	metadata, err := GetMetaData()

	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(metadata))

}

func generateHTML(slug string) Post {
	//just okka post ae kavali dheeniki based on the slug. so taking entire Metadata struct into the fucntion is just meh. but we still need something that can be given as slug easily.
	var result Post

	//open the file system.

	return result
}
