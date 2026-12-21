package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
)

func copyFile(src, dst string) (int, error) {

	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		fmt.Println(err)
		return 0, err
	}
	defer out.Close()

	n, copyErr := io.Copy(out, in)
	closeErr := out.Close()

	if copyErr != nil {
		return int(n), copyErr
	}

	return int(n), closeErr
}

func main() {

	src := flag.String("in", "folder/file.txt", "путь к читаемому файлу")
	dst := flag.String("out", "folder/file.txt", "путь к новому файлу")
	flag.Parse()
	n, err := copyFile(*src, *dst)
	if err != nil {
		log.Fatalln(err)
	}
	fmt.Println(n)

}
