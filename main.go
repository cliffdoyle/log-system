package main

import (
	"fmt"
)

func main() {
	// f,err := os.Create("test,txt")
	// if err != nil {
	// 	panic(err)
	// }
	// defer f.Close()

	// newStore,err :=log.NewStore(f)
	// if err !=nil{
	// 	panic(err)
	// }
	// n,pos,err := newStore.Append([]byte("hello world"))
	// if err != nil {
	// 	panic(err)
	// }

	// readBytes, err := newStore.Read(pos)
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(string(readBytes))

	// 	fmt.Println(pos)
	// 	fmt.Println(n)
	// 	fmt.Println(newStore.Size)
	// 	fmt.Println(newStore.Buf)

	arr := [5]int{1, 2, 3, 4, 5}
	sl1 := arr[1:3]
	// sl1[:0]
	fmt.Println(sl1)
	fmt.Println(sl1[:0])
	fmt.Println(len(sl1))
}
