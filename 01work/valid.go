package main

func isValid(s string) bool {
	if len(s)%2 != 0 {
		return false
	}
	mp := map[rune]rune{'(': ')', '[': ']', '{': '}'}
	stack := []rune{}
	for _, c := range s {
		if v := mp[c]; v > 0 { // c 是左括号
			stack = append(stack, v) // 入栈
		} else { // c 是右括号
			if len(stack) == 0 || stack[len(stack)-1] != c {
				return false // 没有左括号，或者左括号类型不对
			}
			stack = stack[:len(stack)-1] // 出栈
		}
	}
	return len(stack) == 0 // 所有左括号必须匹配完毕
}

/*func main() {
	println(isValid("({})"))
}*/
