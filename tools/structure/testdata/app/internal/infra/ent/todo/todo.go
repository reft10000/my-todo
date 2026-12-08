package todo

const Table = "todos"

func ID(id string) func() { return func() {} }
