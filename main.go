package main

import (
	"fmt"
)

func main() {
	e1 := Employee{
		Name:     "Egor",
		Age:      22,
		Position: "middle",
		Salary:   1111,
	}
	e2 := Employee{
		Name:     "Andrey",
		Age:      35,
		Position: "middle",
		Salary:   2133,
	}
	e3 := Employee{
		Name:     "Pasha",
		Age:      31,
		Position: "junior",
		Salary:   1250,
	}
	e4 := Employee{
		Name:     "Denis",
		Age:      29,
		Position: "senior",
		Salary:   6666,
	}
	fmt.Println("Структуры и методы!")
	work1 := e1.Info()
	fmt.Println(work1)
	work2 := e2.Info()
	fmt.Println(work2)
	work3 := e3.Info()
	fmt.Println(work3)
	work4 := e4.Info()
	fmt.Println(work4)
	fmt.Println("\nМассивы и срезы!")
	var listEmployee []Employee
	listEmployee = append(listEmployee, e1)
	listEmployee = append(listEmployee, e2)
	listEmployee = append(listEmployee, e3)
	listEmployee = append(listEmployee, e4)
	for _, employee := range listEmployee {
		fmt.Println("Имя сотрудника:", employee.Name, "\nВозраст сотрудника:", employee.Age, "\nПозиция сотрудника:", employee.Position, "\nЗарплата сотрудника:", employee.Salary)
	}
	fmt.Println("\nMap!")
	employeem := make(map[string]Employee)
	listEmploye := []Employee{
		{Position: "middle", Salary: 3700},
		{Position: "junior", Salary: 999},
	}
	updateEmployee(employeem, listEmploye)
	for position, employee := range employeem {
		fmt.Println("Позиция сотрудника:", position, "\nЗарплата сотрудника:", employee.Salary)
	}
	fmt.Println("\nИнтерфейсы!")
	Printable := e1
	Printable.Print()
	fmt.Println("\nФункции!")
	employee := findName(listEmployee, "Andrey")
	if employee != nil {
		fmt.Println("Имя:", employee.Name, "\nВозраст:", employee.Age, "\nДолжность:", employee.Position, "\nЗарплата:", employee.Salary)
	} else {
		fmt.Println("Сотрудник не найден!")
	}
	fmt.Println(sredAge(listEmployee))
	fmt.Println(sredAgeposition(listEmployee))
}

type Employee struct {
	Name     string
	Age      int
	Position string
	Salary   float64
}

func (e Employee) Info() string {
	return fmt.Sprintf("Имя сотрудника: %s, Возраст сотрудника: %d, Позиция сотрудника: %s, Зарплата сотрудника: %f", e.Name, e.Age, e.Position, e.Salary)
}

func updateEmployee(employeem map[string]Employee, listEmployee []Employee) {
	for _, employee := range listEmployee {
		employeem[employee.Position] = employee
	}
}

type Printable interface {
	Print()
}

func (e Employee) Print() {
	fmt.Println("Данные сотрудника!", "\nИмя сотрудника:", e.Name, "\nВозраст сотрудника:", e.Age, "\nПозиция сотрудника:", e.Position, "\nЗарплата сотрудника:", e.Salary)
}

func findName(listEmployee []Employee, name string) *Employee {
	for i := range listEmployee {
		if listEmployee[i].Name == name {
			return &listEmployee[i]
		}
	}
	return nil
}

func sredAge(listEmployee []Employee) float64 {
	var sum float64
	var sred float64
	for i := range listEmployee {
		sum += float64(listEmployee[i].Age)
		sred = float64(sum / float64(len(listEmployee)))
	}
	return sred
}

type zxc struct {
	Position string
	Age      float64
	Salary   float64
	Kol      int
}

func sredAgeposition(listEmployee []Employee) []zxc {
	var middle zxc = zxc{Position: "middle", Age: 0, Salary: 0, Kol: 0}
	var senior zxc = zxc{Position: "senior", Age: 0, Salary: 0, Kol: 0}
	var junior zxc = zxc{Position: "junior", Age: 0, Salary: 0, Kol: 0}
	for i := range listEmployee {
		if listEmployee[i].Position == "middle" {
			middle.Kol++
			middle.Age += float64(listEmployee[i].Age)
			middle.Salary += listEmployee[i].Salary
		}
		if listEmployee[i].Position == "senior" {
			senior.Kol++
			senior.Age += float64(listEmployee[i].Age)
			senior.Salary += listEmployee[i].Salary
		}
		if listEmployee[i].Position == "junior" {
			junior.Kol++
			junior.Age += float64(listEmployee[i].Age)
			junior.Salary += listEmployee[i].Salary
		}
	}
	if middle.Kol != 0 {
		middle.Age = middle.Age / float64(middle.Kol)
		middle.Salary = middle.Salary / (float64(middle.Kol))
	}
	if senior.Kol != 0 {
		senior.Age = senior.Age / float64(senior.Kol)
		senior.Salary = senior.Salary / (float64(senior.Kol))
	}
	if junior.Kol != 0 {
		junior.Age = junior.Age / float64(junior.Kol)
		junior.Salary = junior.Salary / (float64(junior.Kol))
	}
	result := []zxc{}
	result = append(result, middle)
	result = append(result, senior)
	result = append(result, junior)
	return result
}

/*Так сделал ИИ
package main

import "fmt"

type zxc struct {
    Position string  // Position name
    Age      float64 // Average age
    Salary   float64 // Average salary
    Kol      int     // Number of employees
}

type Employee struct {
    Name     string
    Age      int
    Position string
    Salary   float64
}

func CalculateAverages(employees []Employee) []zxc {
    // Map to track sums dynamically (key: position)
    sums := make(map[string]zxc)

    // Sum age and salary for each position
    for , emp := range employees {
        if , exists := sums[emp.Position]; !exists {
            // Initialize if position is new
            sums[emp.Position] = &zxc{
                Position: emp.Position,
                Age:      0,
                Salary:   0,
                Kol:      0,
            }
        }

        // Update sums
        ptr := sums[emp.Position]
        ptr.Kol++
        ptr.Age += float64(emp.Age)
        ptr.Salary += emp.Salary
    }

    // Convert the map into a slice (now with averages computed)
    result := make([]zxc, 0, len(sums))
    for _, stat := range sums {
        if stat.Kol > 0 {
            // Compute averages
            stat.Age /= float64(stat.Kol)
            stat.Salary /= float64(stat.Kol)
        }
        result = append(result,stat)
    }

    return result
}

func main() {
    employees := []Employee{
        {"Alice", 30, "middle", 50000},
        {"Bob", 40, "senior", 70000},
        {"Charlie", 25, "junior", 30000},
        {"David", 35, "middle", 55000},
        {"Eve", 28, "intern", 20000},
    }

    averages := CalculateAverages(employees)
    fmt.Printf("%+v\n", averages)
}
*/
