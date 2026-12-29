// Package log writes only to the console. Do not persist request data or personal information.
package log

import (
	"log"
	"os"

	"github.com/fatih/color"
)

var (
	InfoColor  = color.New(color.FgGreen).SprintFunc()
	ErrorColor = color.New(color.FgRed).SprintFunc()
	console    = log.New(os.Stdout, "", log.Ldate|log.Ltime|log.Lmicroseconds)
)

func Info(v ...interface{})  { console.Println(append([]interface{}{InfoColor("[INFO]")}, v...)...) }
func Error(v ...interface{}) { console.Println(append([]interface{}{ErrorColor("[ERROR]")}, v...)...) }
