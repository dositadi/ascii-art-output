package utils

const (
	ERR       = "No input parsed."
	ERRDETAIL = "You did not enter the string you want us to draw.\nTry running the program again with this syntax: go run main.go <text_input>"

	SERVER_ERR        = "Server Error."
	SERVER_ERR_DETAIL = "An internal error occurred with the server."

	MULTI_INPUT_ERR        = "Invalid inputs."
	MULTI_INPUT_ERR_DETAIL = "You entered invalid input, three input string are needed.\nTry running the program again with this syntax: go run main.go --input=<outfilename> <text_input> <banner>"
)
