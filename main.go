package main

import "time"

func main() {
	done:=make(chan bool)
	go greet("NICE to meet you",done)
	go greet("How are you",done)
	go slowGreet("How... are... you...",done)
	go greet("I hope you are doing well",done)
	// <-done
	// <-done
	// <-done
	// <-done
	for range done{

	}
}

func slowGreet(input string,doneChannel chan bool) {
	time.Sleep(3*time.Second)
	println(input)
	doneChannel<-true
	close(doneChannel)
}

func greet(input string,doneChannel chan bool) {
	println(input)
	doneChannel<-true
}