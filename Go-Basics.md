# Go basics

Short examples to keep nearby while learning. Each snippet is independent.

## Variables and constants

```go
var amount int = 1000 // explicit type
rate := 0.07          // short declaration; only inside a function
amount = 1200          // reassign with =
const years = 10       // cannot be reassigned
```

Common types include `int`, `float64`, `string`, and `bool`. Go infers a type
when one is clear, as with `rate`.

## Input and output

```go
rate := 0.07
value := 123.456
var name string
fmt.Print("Name: ")                 // no newline
fmt.Scan(&name)                     // reads whitespace-separated input
fmt.Println("Hello,", name)         // adds spaces and a newline
fmt.Printf("Rate: %.2f%%\n", rate)  // formatted output
text := fmt.Sprintf("$%.2f", value) // formatted string; does not print
```

`fmt.Scanln(&value)` reads input up to a newline. `fmt.Scanf("%d", &count)`
uses a format string (here `%d` means an integer). Check the returned error
when input may be invalid:

```go
if _, err := fmt.Scan(&count); err != nil {
    fmt.Println("Could not read count:", err)
}
```

## Functions and return types

The return type goes after the parameter list. `main` has no parameters and
no return value.

```go
func double(n int) int {
    return n * 2
}

func divide(a, b float64) (float64, error) { // multiple return values
    if b == 0 {
        return 0, fmt.Errorf("cannot divide by zero")
    }
    return a / b, nil
}
```

Call a function and handle both returned values:

```go
result, err := divide(10, 2)
if err != nil {
    fmt.Println("Error:", err)
    return
}
fmt.Println(result)
```

## Conditions and loops

```go
if amount > 0 {
    fmt.Println("positive")
} else {
    fmt.Println("zero or negative")
}

for i := 0; i < 3; i++ { // Go's loop form
    fmt.Println(i)
}
```

## Conversions and calculations

Go does not automatically convert between numeric types:

```go
amount := 1000
years := 10
rate := 0.07
futureValue := math.Pow(1+rate, float64(years)) * float64(amount)
```

Import packages used by a snippet, for example `fmt` and `math`.

## File handling

Use the `os` package to read and write files. `ReadFile` returns bytes, so
convert them to a string when needed. `WriteFile` creates or replaces a file.

```go
data, err := os.ReadFile("balance.txt")
if err != nil {
    fmt.Println("Could not read file:", err)
    return
}
text := string(data)

err = os.WriteFile("balance.txt", []byte(text), 0644)
if err != nil {
    fmt.Println("Could not write file:", err)
    return
}
```

## String conversions

Use `strconv` to convert between strings and numbers:

```go
amount, err := strconv.Atoi("1200") // string to int
if err != nil {
    fmt.Println("Invalid number:", err)
    return
}

text := strconv.Itoa(amount) // int to string
```

## Error handling

Go functions often return an error as their last value. Check it right away:
`nil` means success; a non-`nil` error should be handled or returned.

```go
value, err := strconv.Atoi("42")
if err != nil {
    fmt.Println("Could not convert value:", err)
    return
}
fmt.Println(value)
```

## Pointers

A pointer stores a value's memory address. Use `&` to get an address and `*` to
read or change the value at that address. The zero value of a pointer is `nil`;
don't dereference a nil pointer. Go has no pointer arithmetic.

```go
func double(value *int) {
    *value *= 2
}

func main() {
    count := 10
    pointer := &count
    *pointer = 15
    double(pointer)
    fmt.Println(count) // 30
}
```

Go passes arguments by value. Passing a pointer lets a function change the
original value.

## Structs

A struct groups related values. Exported fields start with an uppercase letter
and can be used by other packages.

```go
type User struct {
	Firstname string
	Lastname  string
	Birthdate string
	CreatedAt time.Time
}

user := User{
	Firstname: "Max",
	Lastname:  "Smith",
	Birthdate: "1990-01-01",
	CreatedAt: time.Now(),
}

user.Firstname = "Alex"
```

Go has no constructors, but a function with `New` is commonly used to create
and validate a struct:

```go
func NewUser(firstname, lastname, birthdate string) (User, error) {
	if firstname == "" || lastname == "" || birthdate == "" {
		return User{}, errors.New("all fields are required")
	}
	return User{
		Firstname: firstname,
		Lastname:  lastname,
		Birthdate: birthdate,
		CreatedAt: time.Now(),
	}, nil
}

user, err := NewUser("Max", "Smith", "1990-01-01")
```

Use `&` to create a pointer to a struct and `*` to dereference it. Go allows
direct field access through a struct pointer.

```go
pointer := &user
pointer.Firstname = "Alex" // automatically dereferences pointer
fmt.Println((*pointer).Firstname)
```

A method has a receiver between `func` and the method name. A value receiver
works on a copy; a pointer receiver can update the original struct.

```go
func (u User) Output() {
	fmt.Println(u.Firstname, u.Lastname)
}

func (u *User) ClearName() {
	u.Firstname = ""
	u.Lastname = ""
}

user.Output()
user.ClearName() // Go automatically takes the address of user
```

Use pointer receivers when the method mutates data or should avoid copying a
large struct. It is usually consistent to use pointer receivers for all methods
of a struct.

Embedding promotes fields and methods from one struct into another.

```go
type Address struct {
	City string
}

type Customer struct {
	User
	Address
	Active bool
}

customer := Customer{User: user, Address: Address{City: "Berlin"}}
fmt.Println(customer.Firstname) // promoted from embedded User
fmt.Println(customer.City)      // promoted from embedded Address
```
 