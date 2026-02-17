package main

type TStack[T any] struct {
	Data []T
}

func (stack *TStack[T]) Push(data T) {
	stack.Data = append(stack.Data, data)
}

func (stack *TStack[T]) peek() (T, bool) {
	var returnValue T
	if len(stack.Data) == 0 {
		return returnValue, false
	}
	return stack.Data[len(stack.Data)-1], true
}

func (stack *TStack[T]) pop() (T, bool) {
	var returnValue T
	if stack.Data == nil {
		return returnValue, false
	}
	returnValue = (stack.Data)[len(stack.Data)-1]
	stack.Data = (stack.Data)[:len(stack.Data)-1]
	return returnValue, true
}

func (stack *TStack[T]) empty() bool {
	return len(stack.Data) == 0
}

func (stack *TStack[T]) size() int {
	return len(stack.Data)
}
