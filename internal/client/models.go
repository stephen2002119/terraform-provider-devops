package client

type Engineer struct {
    Name string `json:"name"`
    ID string `json:"id"`
    Email string `json:"email"`
}

type Dev struct {
    Name string `json:"name"`
    ID string `json:"id"`
    Engineers []Engineer `json:"engineers"`
}
