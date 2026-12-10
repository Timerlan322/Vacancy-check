package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Vacancy struct {
	Company string
	Grade   string
	Salary  int
}

func main() {
	vacancies := make([]Vacancy, 0, 10)

	vacancies = append(vacancies, Vacancy{
		Company: "Ozon",
		Grade:   "Junior",
		Salary:  50000,
	})

	vacancies = append(vacancies, Vacancy{
		Company: "Yandex",
		Grade:   "Middle",
		Salary:  150000,
	})

	vacancies = append(vacancies, Vacancy{
		Company: "T Bank",
		Grade:   "Senior",
		Salary:  350000,
	})

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())

		if len(parts) == 0 {
			continue
		}

		switch parts[0] {
		case "add":
			if len(parts) != 4 {
				fmt.Println("Использование: add <компания> <грейд> <зп>")
				continue
			}

			salary, err := strconv.Atoi(parts[3])
			if err != nil {
				fmt.Println("Зарплата должна быть числом")
				continue
			}

			vacancy := Vacancy{
				Company: parts[1],
				Grade:   parts[2],
				Salary:  salary,
			}

			vacancies = append(vacancies, vacancy)
			fmt.Println("Вакансия добавлена")

		case "list":
			for _, vacancy := range vacancies {
				fmt.Println(vacancy.Company, vacancy.Grade, vacancy.Salary)
			}

		case "top":
			if len(parts) != 2 {
				fmt.Println("Использование: top <N>")
				continue
			}

			n, err := strconv.Atoi(parts[1])
			if err != nil || n <= 0 {
				fmt.Println("Введите положительное число")
				continue
			}

			sorted := slices.Clone(vacancies)

			slices.SortFunc(sorted, func(a, b Vacancy) int {
				if a.Salary > b.Salary {
					return -1
				}
				if a.Salary < b.Salary {
					return 1
				}
				return 0
			})

			if n > len(sorted) {
				n = len(sorted)
			}

			for i := 0; i < n; i++ {
				fmt.Println(sorted[i].Company, sorted[i].Grade, sorted[i].Salary)
			}

		default:
			fmt.Println("Неизвестная команда")
		}
	}
}
