package main

import "fmt"

type NewData struct {
	Name string
}

func main() {
	runAnyStack()
	fmt.Println("")
	fmt.Println("")
	runTypeSafeStack()
}

func runAnyStack() {
	stack := Stack{}
	stack.Push("behnam")
	stack.Push("hasan")
	stack.Push(1)
	stack.Push("س")

	fmt.Println("stack element  -- > ", stack)
	fmt.Println(stack.pop())
	fmt.Println("stack element after pop -- > ", stack)
	fmt.Println("stack size  -- > ", stack.size())
	fmt.Println(stack.peek())
	fmt.Println(stack.empty())
}

func runTypeSafeStack() {

	//stack := TStack[int]{}
	//stack.Push(1)
	//stack.Push(2)
	//stack.Push(3)
	//
	//var stack TStack[string]
	//stack.Push("behnam")
	//stack.Push("hasan")
	//stack.Push("س")

	stack := TStack[NewData]{}
	stack.Push(NewData{"a"})
	stack.Push(NewData{"b"})
	stack.Push(NewData{"c"})

	fmt.Println("stack element  -- > ", stack)
	fmt.Println(stack.pop())
	fmt.Println("stack element after pop -- > ", stack)
	fmt.Println("stack size  -- > ", stack.size())
	fmt.Println(stack.peek())
	fmt.Println(stack.empty())
}
