package main

func main() {

	if age := 19; age >= 18 {
		print("can vote age= ", age)
	} else if age == 15 {
		print("req 3 years curr= ", age)
	} else {
		print("can't")
	}
}
