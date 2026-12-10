/*
The Strategy pattern is a behavioral design pattern that defines a family of 
interchangeable algorithms or behaviors, encapsulates each one in its own unit, 
and makes them swappable at runtime without altering the client code that uses them.

We can create a 'Strategy Pattern' using with interfaces.
*/

package main
import "fmt"

// 1. Strategy Interface
type PaymentStrategy interface {
	Pay(amount float64)
}

// 2. Concrete Strategies
type KBZPay struct{}

func (k KBZPay) Pay(amount float64) {
	fmt.Printf("Paid %.2f using KBZPay\n", amount)
}

type WaveMoney struct{}

func (w WaveMoney) Pay(amount float64) {
	fmt.Printf("Paid %.2f using WaveMoney\n", amount)
}

type CreditCard struct{
	CardNumber string
}

func (c CreditCard) Pay(amount float64) {
	fmt.Printf("Paid %.2f using Credit Card (%s)\n", amount, c.CardNumber)
}

// 3. Context (User)
type ShoppingCart struct {
	amount float64
	payment PaymentStrategy // used interface as field
}

// Pointer Receiver Method which directly change 'ShoppingCart' fields
func (c *ShoppingCart) Checkout() {
	c.payment.Pay(c.amount)
}

func main() {
	// Checkout with KBZPay
	cart1 := ShoppingCart{
		amount: 1000.0, payment: KBZPay{},
	}
	cart1.Checkout()

	// Change to WaveMoney (Changing Strategy)
	cart1.payment = WaveMoney{}
	cart1.Checkout()

	// Checkout with Credit Card
	cart2 := ShoppingCart{
		amount: 5000.0, 
		payment: CreditCard{
			CardNumber: "1112-3344",
		},
	}
	cart2.Checkout()
}