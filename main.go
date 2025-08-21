package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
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
		reader := bufio.NewReader(os.Stdin)

		fmt.Print("Enter full sentence: ")
		sentence, _ := reader.ReadString('\n')
		err := processor.Encrypt(sentence)
		utils.HaltOnErr(err)
	} else {
		utils.HaltOnErr(errors.New("unknow mode"))
	}
}
