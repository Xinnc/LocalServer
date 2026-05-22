package main

import (
	"fmt"
	"os"
	"os/exec"
)

const PhpPath = "C:\\Users\\Xinnc\\AppData\\Roaming\\Microsoft\\Windows\\Start Menu\\Programs\\JetBrains\\PhpStorm 2025.2.3.lnk\""

func main() {
	command := os.Args[1]
	switch command {
	case "start":
		exec.Command("net", "start", "mysql").Start()
		exec.Command("php", "-S", "localhost:8000", "-t", "D:\\apps\\PhpMyAdmin").Start()
		exec.Command("rundll32", "url.dll,FileProtocolHandler", "http://localhost:8000").Start()
		if len(os.Args) > 2 && os.Args[2] == "yii" {
			exec.Command("cmd", "/c", "start", "", PhpPath).Start()
		}
	case "stop":
		exec.Command("net", "stop", "mysql").Run()
		exec.Command("taskkill", "/F", "/IM", "php.exe").Run()
		exec.Command("taskkill", "/IM", "phpstorm64.exe").Run()
	default:
		fmt.Println("start --------> запуск сервера")
		fmt.Println("start --yii --> запуск сервера и программы")
		fmt.Println("stop ---------> остановка сервера и отключение программы")
	}

}
