package utils

type EnumContainer[T any] interface {
	RegValue(value T)
	HasValue(value T) bool
	GetValues() []T
}

type EnumContainerImp[T comparable] struct {
	values map[T]struct{}
}

func NewEnum[T comparable](values []T) EnumContainerImp[T] {
	enum := EnumContainerImp[T]{
		values: make(map[T]struct{}),
	}
	for _, v := range values {
		enum.RegValue(v)
	}
	return enum
}

func (this *EnumContainerImp[T]) RegValue(value T) {
	this.values[value] = struct{}{}
}

func (this *EnumContainerImp[T]) HasValue(value T) bool {
	_, ok := this.values[value]
	return ok
}

func (this *EnumContainerImp[T]) GetValues() []T {
	keys := make([]T, 0, len(this.values))
	for k := range this.values {
		keys = append(keys, k)
	}
	return keys
}
