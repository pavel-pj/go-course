package main

import (
	"fmt"
	"strings"
)

type FileMode int

// TODO: задай флаги через 1 << iota
const (
	ModeRead FileMode = 1 << iota
	ModeWrite
	ModeExecute
)

func Describe(m FileMode) string {
	var parts []string
	// TODO: добавь "read", "write", "execute" для установленных битов

	if m&ModeRead != 0 {
		parts = append(parts, "read")
	}
	if m&ModeWrite != 0 {
		parts = append(parts, "write")
	}
	if m&ModeExecute != 0 {
		parts = append(parts, "execute")
	}

	return strings.Join(parts, " ")
}

func main() {
	fmt.Println(ModeRead, ModeWrite, ModeExecute)
	d := Describe(ModeRead + ModeWrite)
	//Выход: "read write"
	fmt.Println(d)
}
