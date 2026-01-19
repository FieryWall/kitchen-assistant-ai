package tools

type toolValidator[T any] interface {
	validate(args *T) (isValid bool, err error)
}
