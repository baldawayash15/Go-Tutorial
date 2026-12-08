package main

import "fmt"

type Product struct {
	id    string
	title string
	price float64
}

func main() {
	// 1)
	hobbies := [3]string{"Reading", "Watching", "Coding"}
	fmt.Println(hobbies)

	// 2)
	firstHobby := hobbies[0]
	resthobbies := hobbies[1:]
	fmt.Println(firstHobby)
	fmt.Println(resthobbies)

	// 3)
	mainHobbies := hobbies[:2]
	fmt.Println(mainHobbies)

	//4)
	fmt.Println(cap(mainHobbies))
	mainHobbies = mainHobbies[1:3]
	fmt.Println(mainHobbies)

	// 5)
	courseGoals := []string{"Beginner", "Advanced"}
	fmt.Println(courseGoals)

	//6)
	courseGoals[1] = "Intermediate"
	fmt.Println(courseGoals)

	courseGoals = append(courseGoals, "Master")
	fmt.Println(courseGoals)

	// 7)
	productsList := []Product{
		{
			"first-product",
			"A First Product",
			12.99,
		},
		{
			"second-product",
			"A Second Product",
			11.45,
		},
	}
	fmt.Println(productsList)

	newProduct := Product{
		"third-product",
		"A Third Product",
		15.99,
	}

	productsList = append(productsList, newProduct)
	fmt.Println(productsList)
}
