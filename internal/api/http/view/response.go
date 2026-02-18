package view

type Response struct {
	Data any    `json:"data"`
	Err  string `json:"error"`
}
