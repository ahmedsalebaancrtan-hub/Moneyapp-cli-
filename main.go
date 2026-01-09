package main

import "fmt"

var choice int
var deposited float64
var balance float64 = 100;
var pin  int = 1234

func CheckPin() bool{
	var enteredPin int
	fmt.Print("please enter your pin :")
	fmt.Scanln(&enteredPin)

	if pin != enteredPin{
		fmt.Println("password waa khaldan yahay")
		return false
	}
	return  true

}


func CheckBalance () {
	 is_pinorrect := CheckPin()
	 if !is_pinorrect {
		return
	 }
	
	fmt.Printf("hadhaagaagu waa $%.2f \n", balance)
}


func SendMoney() {
	is_pincorrect := CheckPin()
	if !is_pincorrect{
		return
	}
	var amount float64
	fmt.Print("fadlan geli lacagta aad rabto inad dirto \n: " )
	
	fmt.Scanln(&amount)

	if amount <= 0 {
		fmt.Println("waxad diri kartaa wax ka badan keliya 0.1 \n :")
		CheckBalance()
		return
	}
	if amount > balance {
		fmt.Print("hadhagaagu kuguma filna \n:")
		CheckBalance()
		return
	}


	balance = balance - amount
	fmt.Println("lacagta waa la diray \n ")
	CheckBalance()
	fmt.Printf("")
	
}
func deposit() {
	ispincorrect := CheckPin()
	if !ispincorrect{
		return
	}
	
	fmt.Print("geli lacagta aad dhigayso : ")
	fmt.Scanln(&deposited)

	if deposited <= 0 {
		fmt.Printf("waxaad dhigi kartaa lacag ka badan 0.1 : ")
		return
	}

	balance = balance + deposited

	fmt.Printf("lacagta waa lagu daray acounkaaga \n")
	CheckBalance()
	fmt.Printf("")

}


func main() {

	for {
	fmt.Println(" \n welcome to MoneySend")
	fmt.Println("please chose an option")
	fmt.Println("________________________________")

	fmt.Println("1. hadhaagaaga eeg")
	fmt.Println("2. Lacag dirid")
	fmt.Println("3. lacag dhigasho")
	fmt.Println("4. ka bax")
	fmt.Println()

	fmt.Print("Answer :")

	fmt.Scanln(&choice)


	switch choice {
	case 1 :
	CheckBalance()
	case 2:
		SendMoney()
	case 3:
		deposit()
	case 4:
		fmt.Println("by ")
		return
	default:
		fmt.Println("waxad dooratay number khaldan")

	}
	}



	

}