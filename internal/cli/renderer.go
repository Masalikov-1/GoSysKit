package cli

import "fmt"

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	cyan   = "\033[36m"
	gray   = "\033[90m"
)

func Header(title string) {
	fmt.Println()
	fmt.Println(cyan + bold + "=================================" + reset)
	fmt.Println(cyan + bold + "       " + title + reset)
	fmt.Println(cyan + bold + "=================================" + reset)
}

func Section(title string) {
	fmt.Println()
	fmt.Println(gray + "---- " + title + " ----" + reset)
}

func Success(message string) {
	fmt.Println(green + "[SUCCESS] " + message + reset)
}

func Warning(message string) {
	fmt.Println(yellow + "[WARNING] " + message + reset)
}

func Error(message string) {
	fmt.Println(red + "[ERROR] " + message + reset)
}

func Info(message string) {
	fmt.Println(cyan + "[INFO] " + message + reset)
}

func Reset() {
	fmt.Print(reset)
}
