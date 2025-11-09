package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

type Problem struct {
	question string
	answer   string
}

func getProblems(fileName string) []Problem {

	data, err := os.Open(fileName)

	if err != nil {
		log.Fatal("cannot read file")
	}

	csv, csvErr := csv.NewReader(data).ReadAll()

	if csvErr != nil {
		log.Fatal("Csv error")
	}

	problems := make([]Problem, len(csv))

	for i, value := range csv {
		problems[i] = Problem{
			question: value[0],
			answer:   strings.TrimSpace(value[1]),
		}
	}

	return problems

}

func main() {
	fileName := flag.String("file", "problems.csv", "Questions file name")
	flag.Parse()

	questions := getProblems(*fileName)
	correct := 0

	reader := bufio.NewReader(os.Stdin)

	timer := time.NewTimer(time.Second * 5)

problemloop:
	for _, problem := range questions {
		ansChan := make(chan string)
		go func() {
			fmt.Println(problem.question, " ?")

			answer, err := reader.ReadString('\n')

			if err != nil {
				log.Fatal("error reading input")
			}

			ansChan <- answer

		}()

		select {
		case <-timer.C:
			fmt.Println("timeout")
			break problemloop
		case ans := <-ansChan:
			if strings.TrimSpace(ans) == problem.answer {
				correct++
			}
		}

	}

	fmt.Printf("Your score is %v/%v", correct, len(questions))
}
