package library

type Book struct{
	ID String
	Title String
	Author String
	IsBorrowed Bool
}

type Library struct{
	books map[string]Book
}

func NewLibrary() *Library {
    return &Library{
        books: make(map[string]Book),
    }
}
