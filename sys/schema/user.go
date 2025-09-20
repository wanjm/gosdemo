package schema

type Hello struct {
	Name string `json:"name"`
	Age  int    `json:"age" default:"10"`
}
type HelloResp struct {
	Word string `json:"word"`
}
