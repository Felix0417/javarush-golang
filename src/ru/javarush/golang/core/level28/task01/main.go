package main

import (
	"domain"
	"fmt"
	"os"
)

func main() {
	// Ввод/вывод живёт здесь, домен — в пакете domain.
	var id int
	var name string
	var age int
	fmt.Fscan(os.Stdin, &id, &name, &age)

	user, err := domain.NewUser(id, name, age)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Printf("created: %d %s %d\n", user.ID, user.Name, user.Age)
}
