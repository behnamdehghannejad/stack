package main

type Stack struct {
	Data []any
}

func (stack *Stack) Push(data any) {
	if stack.Data == nil {
		stack.Data = []any{data}
	} else {
		stack.Data = append(stack.Data, data)
	}
}

func (stack *Stack) peek() (any, bool) {
	if len(stack.Data) == 0 {
		return "", false
	}
	return stack.Data[len(stack.Data)-1], true
}

func (stack *Stack) pop() (any, bool) {
	if stack.Data == nil {
		return "", false
	}
	popValue := (stack.Data)[len(stack.Data)-1]
	stack.Data = (stack.Data)[:len(stack.Data)-1]
	return popValue, true
}

func (stack *Stack) empty() bool {
	return len(stack.Data) == 0
}

func (stack *Stack) size() int {
	return len(stack.Data)
}
