package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"sync"
)

type store struct {
	*os.File
	mu   sync.Mutex
	Buf  *bufio.Writer
	Size uint64
}

func main() {
	file,err:=os.Create("log")
	if err!=nil{
		panic(err)
	}
	defer file.Close()
	data := "hi"
	s:=&store{
	File: file,
	Size: 0,
	Buf:  bufio.NewWriter(file),
	}

	err=binary.Write(s.Buf,binary.LittleEndian,uint64(len(data)))
	if err!=nil{
		panic(err)
	}
	n,err:=s.Buf.Write([]byte(data))
	if err!=nil{
		panic(err)
	}
	s.Size+=uint64(n)
	fmt.Println(s.Buf)
	s.Buf.Flush()

}
