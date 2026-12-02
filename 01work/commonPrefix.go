package main

import "fmt"

func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	s0 := strs[0]
	fmt.Printf("str[i]= %s    -----   ", string(s0))
	// skey := strs[1:len(strs)]
	for i, key := range s0 {
		fmt.Printf("%d str[i]= %s    -----   ", i, string(key))
		for _, str := range strs {
			fmt.Println()
			fmt.Printf("%d str[i]= %s    -----   ", i, string(str[i]))
			if i == len(str) || str[i] != byte(key) { // 这一列有字母缺失或者不同
				return s0[:i] // 0 到 j-1 是公共前缀
			}
		}
	}
	return s0
}

/*func main() {
	str := longestCommonPrefix([]string{"flower", "flow", "flight"})
	fmt.Println(str)
}
*/
