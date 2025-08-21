package main

import (
	"errors"
	"flag"
	"fmt"
	"sym_key/processor"
	"sym_key/utils"
)

var cipherMode = flag.Bool("cipher", false, "Enable cipher mode")
var decipherMode = flag.Bool("decipher", false, "Enable decipher mode")

func main() {
	flag.Parse()

	if *cipherMode && *decipherMode {
		utils.HaltOnErr(errors.New("please specify only one mode at a time"))
	}

	if *decipherMode {
		decriptedBytes, err := processor.Decrypt()
		utils.HaltOnErr(err)

		fmt.Println(string(decriptedBytes))
	} else if *cipherMode {

	} else {
		utils.HaltOnErr(errors.New("unknow mode"))
	}
}
