package main

import (
	"fmt"
	"math"
	"time"
)

// Structs
type Student struct {
	Name  string
	Age   int
	Grade string
}

type Employee struct {
	Name        string
	BasicSalary float32
	Bonus       float32
	TotalSalary float32
}

type Book struct {
	Title  string
	Author string
	Price  float64
}

type Circle struct {
	Radius float64
}

func main() {
	for {
		printMenu()
		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			swapNumbers()
		case 2:
			incrementNumber()
		case 3:
			sumOfArray()
		case 4:
			modifyStudentStruct()
		case 5:
			createStudent()
		case 6:
			calculateEmployeeSalary()
		case 7:
			compareBooks()
		case 8:
			circleArea()
		case 9:
			arrayOfStudents()
		case 10:
			pointerToStudents()
		case 11:
			fmt.Println("Exiting... Goodbye!")
			time.Sleep(1 * time.Second)
			return
		default:
			fmt.Println("Invalid choice, try again.")
		}
	}
}

func printMenu() {
	fmt.Println("\n=== Exercises Menu ===")
	fmt.Println("1. Swap Two Numbers Using Pointers")
	fmt.Println("2. Increment a Number Using Pointer")
	fmt.Println("3. Sum and Average of Array Using Pointers")
	fmt.Println("4. Modify Struct Field Using Pointer")
	fmt.Println("5. Create Student Struct")
	fmt.Println("6. Employee Salary Calculator")
	fmt.Println("7. Compare Two Books")
	fmt.Println("8. Circle Area Calculation")
	fmt.Println("9. Array of Students")
	fmt.Println("10. Pointer to Array of Students")
	fmt.Println("11. Exit")
}

// ===================== Exercise Functions =====================

func swapNumbers() {
	a, b := getTwoNumbers()
	pa, pb := &a, &b
	*pa, *pb = *pb, *pa
	fmt.Println("After swapping:", "a =", a, "b =", b)
}

func incrementNumber() {
	fmt.Print("Enter a number: ")
	var n int
	fmt.Scan(&n)
	ptr := &n
	*ptr++
	fmt.Println("After increment, number =", n)
}

func sumOfArray() {
	arr := getIntArrayInput()
	sum, avg := 0, 0.0
	for _, v := range arr {
		sum += v
	}
	avg = float64(sum) / float64(len(arr))
	fmt.Println("Array:", arr)
	fmt.Println("Sum:", sum, "Average:", avg)
}

func modifyStudentStruct() {
	fmt.Print("Enter student name: ")
	var name string
	fmt.Scan(&name)
	fmt.Print("Enter student age: ")
	var age int
	fmt.Scan(&age)
	student := &Student{Name: name, Age: age}
	for {
		fmt.Print("1-Change Name, 2-Change Age, 3-Exit: ")
		var opt int
		fmt.Scan(&opt)
		switch opt {
		case 1:
			fmt.Print("Enter new name: ")
			fmt.Scan(&student.Name)
		case 2:
			fmt.Print("Enter new age: ")
			fmt.Scan(&student.Age)
		case 3:
			fmt.Println("Updated student:", student.Name, student.Age)
			return
		default:
			fmt.Println("Invalid option")
		}
	}
}

func createStudent() {
	fmt.Print("Enter student name: ")
	var name string
	fmt.Scan(&name)
	fmt.Print("Enter student age: ")
	var age int
	fmt.Scan(&age)
	fmt.Print("Enter student grade: ")
	var grade string
	fmt.Scan(&grade)
	student := Student{Name: name, Age: age, Grade: grade}
	fmt.Printf("Student: %+v\n", student)
}

func calculateEmployeeSalary() {
	fmt.Print("Enter employee name: ")
	var name string
	fmt.Scan(&name)
	fmt.Print("Enter basic salary: ")
	var bs float32
	fmt.Scan(&bs)
	fmt.Print("Enter bonus: ")
	var bonus float32
	fmt.Scan(&bonus)
	emp := Employee{Name: name, BasicSalary: bs, Bonus: bonus, TotalSalary: bs + bonus}
	fmt.Printf("Employee: %+v\n", emp)
}

func compareBooks() {
	books := make([]Book, 2)
	for i := 0; i < 2; i++ {
		fmt.Printf("Enter details for book %d\n", i+1)
		fmt.Print("Title: ")
		fmt.Scan(&books[i].Title)
		fmt.Print("Author: ")
		fmt.Scan(&books[i].Author)
		fmt.Print("Price: ")
		fmt.Scan(&books[i].Price)
	}
	if books[0].Price > books[1].Price {
		fmt.Println("More expensive book:", books[0].Title)
	} else if books[1].Price > books[0].Price {
		fmt.Println("More expensive book:", books[1].Title)
	} else {
		fmt.Println("Both books have the same price")
	}
}

func circleArea() {
	fmt.Print("Enter radius of circle: ")
	var r float64
	fmt.Scan(&r)
	c := Circle{Radius: r}
	area := math.Pi * c.Radius * c.Radius
	fmt.Println("Circle radius:", c.Radius, "Area:", area)
}

func arrayOfStudents() {
	fmt.Print("Enter number of students: ")
	var n int
	fmt.Scan(&n)
	students := make([]Student, n)
	for i := 0; i < n; i++ {
		fmt.Printf("Enter name of student %d: ", i+1)
		fmt.Scan(&students[i].Name)
	}
	fmt.Println("Students list:")
	for i, s := range students {
		fmt.Printf("%d. %s\n", i+1, s.Name)
	}
}

func pointerToStudents() {
	fmt.Print("Enter number of students: ")
	var n int
	fmt.Scan(&n)
	students := make([]Student, n)
	for i := 0; i < n; i++ {
		fmt.Printf("Enter name of student %d: ", i+1)
		fmt.Scan(&students[i].Name)
		fmt.Printf("Enter grade of student %d: ", i+1)
		fmt.Scan(&students[i].Grade)
	}
	printAndEditStudentGrades(&students)
}

func printAndEditStudentGrades(students *[]Student) {
	fmt.Println("Students list:")
	for i, s := range *students {
		fmt.Printf("%d. %s - %s\n", i+1, s.Name, s.Grade)
	}
	fmt.Print("Do you want to edit a grade? (Y/N): ")
	var choice string
	fmt.Scan(&choice)
	if choice == "Y" || choice == "y" {
		var id int
		fmt.Print("Enter student number to edit: ")
		fmt.Scan(&id)
		if id > 0 && id <= len(*students) {
			fmt.Print("Enter new grade: ")
			fmt.Scan(&(*students)[id-1].Grade)
			printAndEditStudentGrades(students)
		}
	}
}

// ===================== Helper Functions =====================

func getTwoNumbers() (int, int) {
	var a, b int
	fmt.Print("Enter first number: ")
	fmt.Scan(&a)
	fmt.Print("Enter second number: ")
	fmt.Scan(&b)
	return a, b
}

func getIntArrayInput() []int {
	fmt.Print("Enter array length: ")
	var n int
	fmt.Scan(&n)
	arr := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Printf("Enter element %d: ", i+1)
		fmt.Scan(&arr[i])
	}
	return arr
}
