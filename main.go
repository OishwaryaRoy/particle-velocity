package main

import (
	"fmt"
	"strconv"
	"strings"
)

func particleVelocity(particles []int) int {
	answer := 0

	var i int
	var j int
	for i = 1; i < len(particles); i++ {
		length := 0

		//difference calculates the distance between two consecutive particle position
		difference := particles[i] - particles[i - 1]

		for j = i + 1; j < len(particles); j++ {
			if particles[j] - particles[j - 1] != difference {
				break
			}
			length++
		}
		answer += (length * (length + 1))/2
		i += length
	}
	return answer
}

func main() {
	var input string

	fmt.Println("Enter an array of particles separated by comma(,):")
	_, err := fmt.Scan(&input)
	if err != nil {
		return
	}

	inputArray := strings.Split(input, ",") //converts the string into an array
	fmt.Println(inputArray)

	particleArray := make([]int, len(inputArray))
	for i := 0 ; i < len(inputArray); i++ {

		particleArray[i], _ = strconv.Atoi(inputArray[i]) //converts the array of string to integer

	}

	fmt.Println(particleVelocity(particleArray)) //calls the particleVelocity to calculate the answer
}