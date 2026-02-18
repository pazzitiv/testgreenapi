package usecase

type errorString string

func (s errorString) Error() string {
	return string(s)
}

const (
	ErrInvalidRequest errorString = "INVALID REQUEST"
)
