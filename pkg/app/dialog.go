package app

import "fmt"

// Confirm displays a browser confirmation dialog with message v.
// It returns true if the user confirms and false otherwise.
func Confirm(v string) bool {
	res := Window().Call("confirm", v)
	return res.Truthy()
}

// Confirmf formats according to a format specifier and displays the resulting
// message in a browser confirmation dialog.
// It returns true if the user confirms and false otherwise.
func Confirmf(format string, v ...any) bool {
	return Confirm(fmt.Sprintf(format, v...))
}

// Alert displays a browser alert dialog with message v.
func Alert(v string) {
	Window().Call("alert", v)
}

// Alertf formats according to a format specifier and displays the resulting
// message in a browser alert dialog.
func Alertf(format string, v ...any) {
	Alert(fmt.Sprintf(format, v...))
}
