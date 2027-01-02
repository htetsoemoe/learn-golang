# Go run commands

Run these commands from the project root. The examples use the current program in `0.hello_world/hello.go`.

```sh
# Check the installed Go version
go version

# Run the program
go run ./0.hello_world/hello.go

# Build an executable in the project root
go build -o hello ./0.hello_world/hello.go

# Format the source file
gofmt -w ./0.hello_world/hello.go

# Build an executable program
go build hello.go

# Run an executable program
./hello.exe
```

On Windows, the built executable is named `hello.exe` and can be run with `./hello.exe` in PowerShell (or `hello.exe` in Command Prompt).

## Go topics

### For loops

Go uses `for` for repetition. Its three-part form (`for init; condition; post`) works like a counter loop, while `for condition` works like a while loop. `for range` iterates over collections such as slices, arrays, and maps. In the fruit example, `range` supplies each item's index and value.

### If/else

Go conditions do not need parentheses. An `if` can declare a short-lived variable in its initializer (`if num := 9; ...`); that variable is available throughout the related `if`, `else if`, and `else` branches. The example checks the number and prints whether it is negative, one digit, or multiple digits.

### Switch

A `switch` selects a matching `case` and can list multiple values in one case. The day example distinguishes weekends, Monday, and other weekdays. Cases do not fall through automatically; the `fallthrough` keyword explicitly continues into the next case body. The role example uses it to print the permissions available to an admin.

### Basic data types

Go variables can be declared with an explicit type using `var`, as in the example's `string`, `int`, and `bool` values. Go also has signed and unsigned integer types, floating-point types (`float32` and `float64`), and complex types (`complex64` and `complex128`).

### Arrays

An array stores a fixed number of elements of one type. Its length is part of its type, and its elements can be accessed by zero-based index. Declare and initialize an array with its length and element type:

```go
numbers := [3]int{1, 3, 5}
fmt.Println(numbers[0]) // 1
```

Use a `for` loop with an index or `for range` to visit its elements. Arrays can also be declared with `var numbers [5]int`; the elements are initialized to the type's zero value.

### Slices

A slice is a flexible view over an underlying array. Unlike an array, a slice's length can grow when elements are appended. Create one with a literal or `make`; `len` reports its current length and `cap` reports how much it can grow before needing a larger underlying array:

```go
numbers := make([]int, 3, 5) // length 3, capacity 5
numbers = append(numbers, 10, 20)
fmt.Println(len(numbers), cap(numbers)) // 5 5
```

Use a slice expression such as `numbers[1:3]` to get the elements from index 1 up to, but not including, index 3. Slices can be traversed with `for range`.

Assigning one slice to another copies its slice header, so both may refer to the same underlying array. Use the built-in `copy(destination, source)` to copy elements into a separately allocated slice:

```go
source := []int{10, 20, 30}
destination := make([]int, len(source))
copy(destination, source)
```

### Maps

A map stores values under keys. Its type is written `map[KeyType]ValueType`; initialize it with a map literal or `make` before adding entries. A nil map can be read, but assigning to it causes a runtime panic:

```go
user := map[string]string{
	"name": "Soe",
	"city": "Yangon",
}

user["email"] = "soe@example.com" // add a key
user["city"] = "Mandalay"        // update a key
fmt.Println(user["name"])

scores := make(map[string]int)
scores["Go"] = 10
delete(scores, "Go")
```

Use `for range` to iterate over a map. Map iteration order is unspecified:

```go
for key, value := range user {
	fmt.Println(key, value)
}
```

### Comma-ok idiom

Reading a map key returns its value. To distinguish a missing key from a key holding the value type's zero value, use the two-result form: the second result is `true` when the key exists and `false` otherwise. This pattern is called the comma-ok idiom:

```go
value, ok := user["name"]
if ok {
	fmt.Println("Name:", value)
} else {
	fmt.Println("Name not found")
}
```

### Structs

A struct groups named fields, which can have different types. Declare a struct type with `type` and `struct`, then create values with a composite literal. Fields whose names begin with an uppercase letter are exported from the package; lowercase field names are package-private.

```go
type Person struct {
	FirstName string
	LastName  string
	Age       int
}

person := Person{
	FirstName: "John",
	LastName:  "Doe",
	Age:       30,
}

person.Age = 35 // read or update a field with dot notation
```

### Methods: value and pointer receivers

A method is a function associated with a type through a receiver placed before the method name. A value receiver receives a copy of the value, so assigning to its fields does not update the original struct:

```go
func (p Person) Greet() {
	fmt.Printf("Hello, my name is %s and I am %d.\n", p.FirstName, p.Age)
	p.Age = 99 // changes only the receiver copy
}
```

A pointer receiver receives a pointer to the original value, so its field updates are visible to the caller. Use it when a method must modify the receiver or when copying the value is undesirable:

```go
func (p *Person) SetAge(age int) {
	p.Age = age
}

person.Greet()
person.SetAge(36)
```

Go automatically takes the address of an addressable value when calling a pointer-receiver method, so `person.SetAge(36)` is shorthand for `(&person).SetAge(36)`. A nil pointer receiver is also possible, but the method must check for nil before dereferencing it.

### Struct embedding

Embedding a struct type in another struct reuses its fields and methods. The embedded type's fields can be accessed through the outer value when there is no naming conflict. Initialize the embedded field by its type name in a composite literal:

```go
type ContactInfo struct {
	Email string
}

type Employee struct {
	Position string
	Person
	ContactInfo
}

employee := Employee{
	Position: "Engineer",
	Person: Person{FirstName: "Soe", LastName: "Moe", Age: 30},
	ContactInfo: ContactInfo{Email: "soe@example.com"},
}

fmt.Println(employee.FirstName) // promoted from Person
fmt.Println(employee.Email)     // promoted from ContactInfo
```

Embedding promotes access; it does not create inheritance or a subtype relationship. The embedded values are still available as `employee.Person` and `employee.ContactInfo`.

### Constructor and helper functions

Go has no special constructor syntax. A regular function is often used to create and initialize a struct. By convention, constructor-like functions are commonly named `NewType`; they can apply defaults, validate inputs, and return either a value or a pointer:

```go
type Person struct {
	Name string
	Age  int
}

func NewPerson(name string, age int) *Person {
	if age < 0 {
		age = 0
	}
	return &Person{Name: name, Age: age}
}

person := NewPerson("John Doe", 25)
```

`NewPerson` is an ordinary function, not a language keyword. A helper function can also prepare or validate data without being a constructor.

### Struct tags

Struct tags are string metadata written after a field's type. Packages such as `encoding/json` interpret tags to customize encoding and decoding. In JSON tags, a name changes the JSON key, `omitempty` skips a zero-valued field, and `-` excludes a field:

```go
type Student struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Age       int    `json:"age,omitempty"`
	Password  string `json:"-"`
}

student := Student{FirstName: "Shwe", LastName: "Htet"}
jsonData, err := json.Marshal(student)
if err != nil {
	// handle the encoding error
}
fmt.Println(string(jsonData)) // {"first_name":"Shwe","last_name":"Htet"}
```

Tags do not change a field's Go name or type. JSON encoding uses exported fields, so fields with lowercase names are not included by `encoding/json`.

## Pointers

A pointer stores the memory address of a value. Its type is written `*T`, meaning “pointer to `T`.” The address-of operator `&` gets a variable's address, and the dereference operator `*` accesses or updates the value at that address:

```go
name := "Go Language"
pointer := &name // & gets name's address; pointer has type *string

fmt.Println(pointer)  // the address
fmt.Println(*pointer) // the value at that address

*pointer = "Go"
fmt.Println(name) // Go
```

### Change a value with and without a pointer

Go passes function arguments by value. Passing a regular value gives the function a copy, so changing its parameter does not change the caller's variable. Passing a pointer also copies the pointer, but the copy still points to the same value, so dereferencing it can update the caller's variable:

```go
func changeValue(value int) {
	value = 100 // changes only the local copy
}

func changeValueByPointer(pointer *int) {
	*pointer = 100 // updates the value at the caller's address
}

x := 10
changeValue(x)
fmt.Println(x) // 10

y := 10
changeValueByPointer(&y)
fmt.Println(y) // 100
```

### Create a pointer with `new`

The built-in `new(T)` allocates zero-initialized storage for a value of type `T` and returns a pointer (`*T`) to it. You can assign through that pointer with `*`:

```go
pointer := new(int) // *int pointing to an int with its zero value, 0
fmt.Println(*pointer)

*pointer = 100
fmt.Println(*pointer)
```

### `new` versus `make`

`new` and `make` both relate to allocation, but they are used differently. `new(T)` works with any type and returns `*T` pointing to a zero value. `make` is only for slices, maps, and channels; it initializes their internal data structures and returns the value itself, not a pointer:

```go
integerPointer := new(int)       // *int
numberSlice := make([]int, 3)    // []int, length 3
counts := make(map[string]int)   // map[string]int, ready for assignments
messages := make(chan string, 1) // chan string, buffer size 1
```

For example, `new([]int)` returns a pointer to a nil slice; it does not create a ready-to-use slice backing array. Use `make([]int, length)` when you need an initialized slice.

### Nil pointer dereference

A pointer's zero value is `nil`, meaning it does not point to a value. Dereferencing a nil pointer (`*p`) causes a runtime panic. Check that the pointer is not nil before reading or writing through it:

```go
func printPointer(p *string) {
	if p != nil {
		fmt.Println("Value:", *p)
	} else {
		fmt.Println("Pointer is nil; cannot dereference it")
	}
}

name := "Go Language"
printPointer(&name) // safe: p points to name
printPointer(nil)   // safe: function checks before dereferencing
```

## Interfaces

An interface defines a set of methods a value must provide. A type satisfies an interface implicitly by implementing its methods; Go has no `implements` keyword. This lets a function work with different concrete types through one shared behavior:

```go
type Shape interface {
	Area() float64
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func printArea(shape Shape) {
	fmt.Println("Area:", shape.Area())
}

printArea(Rectangle{Width: 10, Height: 5})
printArea(Circle{Radius: 7})
```

Because both `Rectangle` and `Circle` have an `Area() float64` method, both satisfy `Shape`. A value receiver method is available to both values and pointers to that type; pointer receiver methods require the pointer to implement the interface.

### Empty interface

The empty interface, written `interface{}` or as the alias `any`, has no methods. Since every Go type has all zero methods, any value can be stored in it. Use it when a value's type is not known in advance, then use a type assertion or type switch to inspect the concrete value:

```go
func describe(value any) {
	// The comma-ok form avoids a panic if value is not a string.
	text, ok := value.(string)
	if ok {
		fmt.Println("String length:", len(text))
	}

	switch v := value.(type) {
	case int:
		fmt.Println("Integer:", v)
	case string:
		fmt.Println("String:", v)
	default:
		fmt.Printf("Other type: %T\n", v)
	}
}

describe(42)
describe("Hello")
describe(false)
```

When the accepted types and operations are known, a small interface with the needed methods is usually more descriptive than `any`.

### Strategy pattern with interfaces

The Strategy pattern puts interchangeable behaviors behind a shared interface. A context stores that interface and delegates work to it, so callers can swap implementations without changing the context's code:

```go
type PaymentStrategy interface {
	Pay(amount float64)
}

type KBZPay struct{}

func (KBZPay) Pay(amount float64) {
	fmt.Printf("Paid %.2f using KBZPay\n", amount)
}

type WaveMoney struct{}

func (WaveMoney) Pay(amount float64) {
	fmt.Printf("Paid %.2f using WaveMoney\n", amount)
}

type ShoppingCart struct {
	amount  float64
	payment PaymentStrategy
}

func (cart *ShoppingCart) Checkout() {
	cart.payment.Pay(cart.amount)
}

cart := ShoppingCart{amount: 1000, payment: KBZPay{}}
cart.Checkout()

cart.payment = WaveMoney{} // swap the strategy
cart.Checkout()
```

Each payment type satisfies `PaymentStrategy` by implementing `Pay(float64)`. The cart depends on that interface rather than on a particular payment provider, which makes the behavior replaceable at runtime.

## Modules and packages

A package groups related Go source files in one directory. A module is a versioned collection of packages, rooted at the directory containing `go.mod`. The `module` directive names the module and forms the prefix of its package import paths. For example, the `13.packages/myproject/go.mod` file declares:

```go
module myproject
```

The `calculator` subdirectory declares `package calculator`, so code in the module imports it as `myproject/calculator`:

```go
import "myproject/calculator"

total := calculator.Add(10, 30)
```

To create a module, run `go mod init` from the intended module root. Run module commands such as `go mod tidy`, `go run .`, and `go build ./...` from that module directory. `go.mod` records the module path and dependency requirements; `go.sum` records checksums for downloaded dependencies when needed.

```sh
cd 13.packages/myproject
go mod init myproject # only when creating a new module
go mod tidy
go run .
```

Each directory is one package, and all non-test `.go` files directly in that directory must use the same package name. Import paths are based on the module path plus subdirectory, while the package name in source determines the identifier used after import (for example, `calculator.Add`).

### The `init` function

An `init` function is a special function that Go runs automatically to initialize a package. It takes no parameters and returns no values. A package can have multiple `init` functions; they run after that package's package-level variables are initialized and before the importing package is initialized. The program's `main` function runs after initialization is complete.

```go
package settings

var defaultPort int

func init() {
	defaultPort = 8080
}
```

An `init` function cannot be called directly. Use it for package setup that must happen before use, and prefer explicit constructors or setup functions when initialization needs arguments or can fail.

## Goroutines

A goroutine is a function running concurrently with the code that started it. Put `go` before a function call to start it asynchronously. The call returns right away, so `main` may finish before the goroutine does; use synchronization when the program must wait for its work:

```go
go doWork() // start doWork as a goroutine
```

### Waiting with `sync.WaitGroup`

A `sync.WaitGroup` lets one goroutine wait until a group of goroutines finishes. Call `Add` before starting each goroutine, call `Done` when its work is complete (often with `defer`), and call `Wait` where the program should pause until the counter returns to zero:

```go
func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Worker %d done\n", id)
}

func main() {
	var wg sync.WaitGroup
	for id := 1; id <= 3; id++ {
		wg.Add(1)
		go worker(id, &wg)
	}

	wg.Wait()
	fmt.Println("All workers have finished")
}
```

Goroutines run concurrently, so their output order is not guaranteed. A `WaitGroup` tracks completion; it does not protect shared data from simultaneous access. Use channels or synchronization such as a mutex when goroutines need to coordinate or safely share mutable state.

### Protecting shared data with `sync.Mutex`

The example in `15.goroutines/mutex/mutex.go` starts 1,000 goroutines that increment one shared counter. `counter++` reads, changes, and writes the value; concurrent increments without synchronization can race and lose updates. A `sync.Mutex` allows only one goroutine at a time into the protected section:

```go
var (
	counter int
	mu      sync.Mutex // zero value is ready to use
)

func increment(wg *sync.WaitGroup) {
	defer wg.Done()

	mu.Lock()
	counter++ // critical section: access shared data while locked
	mu.Unlock()
}

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go increment(&wg)
	}
	wg.Wait()
	fmt.Println("Final Counter:", counter) // 1000
}
```

Import `"sync"` for the synchronization types and `"fmt"` for printing. `Lock()` waits until the mutex is available; `Unlock()` releases it. All concurrent accesses to the protected data must follow the same locking rule. Here, reading `counter` after `wg.Wait()` is safe because all workers have finished. The mutex protects updates, while the `WaitGroup` tracks completion.

For a function that should hold the lock until it returns, use `defer` immediately after locking so early returns also release it:

```go
func incrementCounter() {
	mu.Lock()
	defer mu.Unlock()
	counter++
}
```

Do not copy a mutex after it has been used. Use pointer receivers for structs containing a mutex when their methods need to access the same lock.

### Initialize shared configuration with `sync.Once`

The example in `15.goroutines/safe_global_configuration/config.go` creates one configuration on its first use. The type is `sync.Once` (not `sync.once()`); declare a value and call its `Do(func())` method:

```go
type Config struct {
	apiKey    string
	debugMode bool
}

var (
	safeConfigInstance *Config
	safeConfigOnce     sync.Once
)

func GetSafeConfig() *Config {
	safeConfigOnce.Do(func() {
		fmt.Println("Loading safe configuration...")
		safeConfigInstance = &Config{
			apiKey:    "ABCDEFG1234567",
			debugMode: true,
		}
	})
	return safeConfigInstance
}
```

Import `"sync"` and `"fmt"` for this example. The zero value of `sync.Once` is ready to use. For the same `Once` value, `Do` executes the supplied function only once, even when multiple goroutines call it concurrently. Other callers wait for initialization to complete before their `Do` calls return, so they can read the initialized configuration. Each call to `GetSafeConfig()` returns a pointer to the same instance. Do not copy a `Once` after it has been used.

### Getter methods and configuration safety

A getter is an ordinary method that returns a field's value. The receiver syntax `(c *Config)` associates the method with a pointer to `Config`:

```go
func (c *Config) GetAPIKey() string {
	return c.apiKey
}

func (c *Config) GetDebugMode() bool {
	return c.debugMode
}

func main() {
	cfg := GetSafeConfig()
	fmt.Println("API Key:", cfg.GetAPIKey())
	fmt.Println("Debug Mode:", cfg.GetDebugMode())
}
```

The lowercase fields `apiKey` and `debugMode` are unexported: code in other packages cannot access them directly. The uppercase methods are exported. To restrict direct field access from `main`, define `Config` and its initialization in a separate package and use the exported getters from `main`.

Visibility is controlled by package, not by goroutine or struct. In the current example, `Config` and `main` are both in `package main`, so `cfg.apiKey = "new-value"` is allowed. Returning `*Config` shares the instance; getters do not make it immutable.

`sync.Once` protects initialization only. Concurrent reads through these getters are safe if the configuration is never changed after initialization and is obtained through `GetSafeConfig()`. If runtime updates are needed, synchronize both reads and writes, for example with the same `sync.RWMutex` using `RLock`/`RUnlock` in getters and `Lock`/`Unlock` in update methods. Adding a getter alone does not prevent a data race.

## Channels

A channel lets goroutines communicate by sending and receiving values of one type. The example in `16.channels/basic_channels.go` uses a string channel to send a message from a producer goroutine to `main`. Create a channel with `make(chan Type)`, send with `channel <- value`, and receive with `<-channel`:

```go
messages := make(chan string) // create an unbuffered string channel
go producer(messages)        // start the sender concurrently

msg := <-messages // receive a value, waiting until one is sent
fmt.Println(msg)
```

### Basic producer and receiver

Pass a channel to a function with a parameter such as `ch chan string`. The producer sends a string, and `main` receives it:

```go
package main

import (
	"fmt"
	"time"
)

func producer(ch chan string) {
	fmt.Println("Producer: Sending a message...")
	time.Sleep(2 * time.Second) // simulate work before sending
	ch <- "Hello from Producer"
}

func main() {
	messages := make(chan string)
	go producer(messages)

	fmt.Println("Main: Waiting for a message...")
	msg := <-messages
	fmt.Println("Main: Received message:", msg)
}
```

`make(chan string)` creates an unbuffered channel: a send blocks until a receiver is ready, and a receive blocks until a sender is ready. In this example, `main` waits at `msg := <-messages` while the producer sleeps. The channel coordinates delivery; the sleep only simulates work and is not needed for synchronization. The first two printed messages can appear in either order because the goroutines run concurrently.

The `go` keyword matters here. Calling `producer(messages)` directly would block at its send before `main` could reach the receive, causing a deadlock in this program. Receiving the message confirms delivery, but does not wait for any work the producer might do after sending.

### Channel syntax

```go
var ch chan string     // nil channel; not ready for communication
ch = make(chan string) // initialize before use

// These operations need a matching receiver or sender when unbuffered.
ch <- "Hello"  // send a string
value := <-ch  // receive and store a string
<-ch           // receive and discard a string
```

The send and receive lines above show individual operations, not a sequence to run alone in one goroutine. Sending or receiving on a nil channel blocks forever. A channel created with `make(chan string, 2)` has a buffer for two values: sends block when the buffer is full, and receives block when it is empty while the channel remains open.

### Closing a channel

Use `close(ch)` when the sender needs to signal that no more values will be sent. A receiver can check the second result or use `range` to receive until the channel is closed and drained:

```go
messages := make(chan string)
go func() {
	messages <- "Hello"
	close(messages) // sender signals completion
}()

for msg := range messages {
	fmt.Println(msg)
}

msg, ok := <-messages // after draining: msg is "", ok is false
fmt.Println(msg, ok)
```

A receive returns `ok == false` once a channel is closed and all buffered values have been received. Sending on a closed channel or closing it again causes a panic. The single-message example does not need `close`, because `main` receives exactly once and does not wait for further messages; closing a channel is a completion signal, not a requirement for freeing its memory.

### Buffered channels

The example in `16.channels/buffered_channel/buffered_channel.go` uses `make(chan Type, capacity)` to create a channel with space to hold values before they are received:

```go
ch := make(chan int, 2) // capacity: two integers

ch <- 1 // buffer has room; no receiver needed yet
ch <- 2 // buffer is now full
// ch <- 3 // would block here: no concurrent receiver can free space

fmt.Println(<-ch) // 1
fmt.Println(<-ch) // 2
```

Import `"fmt"` for printing. A send blocks when the buffer is full, and a receive blocks when the buffer is empty and the channel is still open. Values are received in send order. `cap(ch)` reports the buffer capacity, and `len(ch)` reports the number of values currently buffered; neither reserves space or guarantees that a later operation will not block when other goroutines are using the channel.

Uncommenting the third send in this example causes a deadlock because the same goroutine cannot reach the receives while blocked on the send. A full buffer alone does not cause a panic: another goroutine can receive a value and let the blocked send proceed.

### Receiving with a channel range loop

The example in `16.channels/range_loop/range_loop.go` closes a buffered channel after sending its values, then receives them with `for value := range channel`:

```go
ch := make(chan int, 5)
ch <- 1
ch <- 2
ch <- 3
close(ch)

for n := range ch {
	fmt.Println(n) // prints 1, 2, 3 on separate lines
}
```

Import `"fmt"` for printing. Closing the channel preserves the buffered values. The loop receives each remaining value and ends only when the channel is both closed and empty. Unlike ranging over a slice, ranging over a channel supplies only the received value, not an index.

A channel does not need to be closed before starting the loop: a producer can send and then close it concurrently. If an open channel becomes empty, the loop waits for another value; it does not end automatically. In this example, omitting `close(ch)` would make the loop block after receiving `3`, eventually causing a deadlock because no sender remains.

### Selecting between channels

The example in `16.channels/select_channels/select.go` uses `select` to wait for communication on either of two channels. Each case contains a send or receive operation:

```go
c1 := make(chan string)
c2 := make(chan string)

go func() {
	time.Sleep(1 * time.Second)
	c1 <- "One"
}()

go func() {
	time.Sleep(2 * time.Second)
	c2 <- "Two"
}()

for i := 0; i < 2; i++ {
	select {
	case msg1 := <-c1:
		fmt.Println("received", msg1)
	case msg2 := <-c2:
		fmt.Println("received", msg2)
	}
}
```

Import `"fmt"` and `"time"`. Each execution of `select` chooses one ready case. Without a `default` case, it blocks until at least one operation can proceed; it does not wait for both channels. The loop runs it twice to receive two messages. The delays normally make `"One"` arrive first, but if multiple cases are ready, Go chooses one using a uniform pseudo-random selection, not source order.

An optional `default` case makes a select proceed immediately when no communication case is ready:

```go
select {
case msg := <-c1:
	fmt.Println(msg)
default:
	fmt.Println("No message ready")
}
```

A send case uses syntax such as `case c1 <- "Hello":`. A nil channel's case cannot proceed. A receive from a closed, drained channel is always ready and returns its element type's zero value; use `value, ok := <-ch` to detect closure when needed. Repeatedly running a select with `default` in a tight loop can consume CPU while waiting.

### Send-only and receive-only channels

The example in `16.channels/send_receive_only/send_receive.go` limits the operations a function can perform through its channel parameter:

```go
func send(ch chan<- string) { // send-only
	ch <- "String data from send only message channel"
}

func receive(ch <-chan string) { // receive-only
	msg := <-ch
	fmt.Println(msg)
}

func main() {
	ch := make(chan string) // bidirectional
	go send(ch)
	receive(ch)
}
```

Import `"fmt"`. `chan T` permits sending and receiving, `chan<- T` permits sending, and `<-chan T` permits receiving. Go checks these restrictions at compile time: receiving from a send-only parameter or sending to a receive-only parameter is an error. A send-only channel can also be closed; a receive-only channel cannot.

A bidirectional channel can be passed to either directional parameter. This restricts access through that parameter without creating a new channel: the sender and receiver still communicate through the same channel. The unbuffered example starts `send` as a goroutine so its send and the receive can meet.

### Channel timeouts with `time.After`

The example in `16.channels/timeout_channel/timeout.go` uses `select` to wait for either a result or a timer. `time.After(duration)` returns a channel that receives a time value after the duration elapses:

```go
ch := make(chan string)

go func() {
	time.Sleep(2 * time.Second)
	ch <- "result"
}()

select {
case res := <-ch:
	fmt.Println(res)
case <-time.After(1 * time.Second):
	fmt.Println("Timeout: operation took too long")
}
```

Import `"fmt"` and `"time"`. In this example, the timeout normally fires before the producer is ready, so the timeout message is printed and `main` returns. If both cases are ready when selected, either can be chosen.

A timeout stops the receiver from waiting; it does not cancel the producer or close the result channel. In a longer-running program, this producer would eventually block on its unbuffered send with no receiver left. For a producer that sends exactly one result, a buffer of one (`make(chan string, 1)`) lets it send and finish even after the receiver times out. To stop the work itself, use cooperative cancellation, such as a `context.Context` that the worker checks.

## Generics

Generics let functions and types work with multiple concrete types while keeping compile-time type checking. A type parameter is declared in square brackets. Its constraint states which types can be used; `any` permits any type, and built-in constraints such as `comparable` require support for `==` and `!=`:

```go
func PrintSlice[T any](items []T) {
	for _, item := range items {
		fmt.Println(item)
	}
}

PrintSlice([]int{2, 4, 6})       // T is inferred as int
PrintSlice[string]([]string{"Go"}) // T can also be written explicitly
```

### Generic constraints

A constraint limits which types can be used as a type argument and lists the operations available to the generic code. A constraint can define a type set with a union (`|`). The `~` operator includes named types whose underlying type matches the listed type:

```go
type Number interface {
	~int | ~float64
}

func Sum[T Number](values []T) T {
	var total T
	for _, value := range values {
		total += value
	}
	return total
}

answer := Sum([]int{1, 2, 3}) // answer is 6
```

For example, `Number` allows `int` and `float64`, plus named types based on those underlying types. Since the body adds values, the constraint includes types that support addition. A type outside the set, such as `string`, cannot be passed to `Sum`.

### The `comparable` constraint

The predeclared `comparable` constraint permits types that support equality operators (`==` and `!=`). This is useful when a generic function needs to compare values, such as searching for an item in a slice:

```go
func Index[T comparable](items []T, target T) int {
	for index, item := range items {
		if item == target {
			return index
		}
	}
	return -1
}

numberIndex := Index([]int{1, 2, 3, 4}, 3) // 2
wordIndex := Index([]string{"foo", "bar"}, "bar") // 1
```

Both the slice elements and search value must have the same type argument `T`, and that type must satisfy `comparable`.

Types can also have type parameters. Methods on a generic type use the type's declared parameters:

```go
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}

	last := len(s.items) - 1
	item := s.items[last]
	s.items = s.items[:last]
	return item, true
}

intStack := Stack[int]{}
intStack.Push(10)
value, ok := intStack.Pop()
```

Here `T` is the type parameter, `any` is its constraint, and `int` is a type argument when creating `Stack[int]`. Use generics when one implementation can safely serve several types; interfaces are a better fit when code needs to work with values by their behavior.

## Functions

### Basic function

Declare a function with `func`, its name, parameter list, and optional result type. Call it by name:

```go
func greet() {
	fmt.Println("Hello!")
}

greet()
```

### Function parameters

Parameters are named and typed. Parameters with the same type can share a type declaration:

```go
func add(a, b int) int {
	return a + b
}
```

### Return values

Specify a result type after the parameter list and return a value with `return`:

```go
func square(n int) int {
	return n * n
}
```

### Multiple returned values

A function can return more than one value. Callers can assign each result, or use `_` to ignore one:

```go
func divide(a, b int) (int, int) {
	return a / b, a % b
}

quotient, remainder := divide(10, 3)
```

### Named return values

Return values can be named in the function signature. Those names act as local variables, and a bare `return` returns their current values:

```go
func split(total int) (whole, half int) {
	whole = total / 2
	half = total - whole
	return
}
```

### Variadic functions

A variadic parameter (`...Type`) accepts zero or more values of that type. Inside the function it behaves like a slice, and it must be the final parameter:

```go
func sum(values ...int) int {
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}

result := sum(1, 2, 3)
```

### Anonymous functions

An anonymous function has no declared name. It can be assigned to a variable and called through that variable:

```go
double := func(n int) int {
	return n * 2
}

result := double(4)
```

### Closures

A closure is a function value that can use variables from its surrounding scope. The returned function below captures `next` and retains its value between calls:

```go
func makeCounter() func() int {
	next := 0
	return func() int {
		next++
		return next
	}
}

counter := makeCounter()
first := counter()  // 1
second := counter() // 2
```
