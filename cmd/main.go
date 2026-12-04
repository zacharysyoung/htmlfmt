package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/zacharysyoung/htmlfmt"
)

var (
	wFlag = flag.Bool("w", false, "write formatted HTML back to input file(s)")
	exit  = 0
)

func usage() {
	fmt.Fprintf(os.Stderr, "usage: htmlfmt [[-w] file...]\nMultiple files assumes -w.\n")
	flag.PrintDefaults()
	os.Exit(2)
}

func main() {
	log.SetPrefix("htmlfmt: ")
	log.SetFlags(0)
	flag.Usage = usage
	flag.Parse()

	switch flag.NArg() {
	case 0:
		if *wFlag {
			log.Fatal("-w flag cannot be used without input file(s)")
		}
		convert(os.Stdin, "")
	case 1:
		path := flag.Arg(0)
		f, err := os.Open(path)
		if err != nil {
			log.Print(err)
			exit = 1
			break
		}
		convert(f, path)
	default:
		*wFlag = true
		for _, path := range flag.Args() {
			f, err := os.Open(path)
			if err != nil {
				log.Print(err)
				exit = 1
			}
			convert(f, path)
		}
	}

	os.Exit(exit)
}

func convert(r io.Reader, path string) {
	switch *wFlag {
	case true:
		buf := &bytes.Buffer{}
		n, err := htmlfmt.Format(r, buf)
		if n == 0 || err != nil {
			log.Printf("wrote %d bytes; err=%v", n, err)
			exit = 1
			return
		}

		f, err := os.Create(path)
		if err != nil {
			log.Print(err)
			exit = 1
			return
		}
		defer f.Close()
		n, err = f.Write(buf.Bytes())
		if n == 0 || err != nil {
			log.Printf("wrote %d bytes; err=%v", n, err)
			exit = 1
			return
		}
	default:
		n, err := htmlfmt.Format(r, os.Stdout)
		if n == 0 || err != nil {
			log.Printf("wrote %d bytes; err=%v", n, err)
			exit = 1
			return
		}
	}
}
