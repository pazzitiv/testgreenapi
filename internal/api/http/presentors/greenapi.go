package presentors

func NewGreenAPIPresenter() *greenAPIPresenter {
	return &greenAPIPresenter{}
}

type greenAPIPresenter struct {
	presenter
}
