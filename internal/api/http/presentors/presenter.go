package presentors

import (
	"encoding/json"

	"testProjectGreenAPI/internal/api/http/view"
)

type presenter struct{}

func (p presenter) Ok(data any) ([]byte, error) {
	d := view.Response{
		Data: data,
	}
	return json.Marshal(&d)
}

func (p presenter) Err(err error) ([]byte, error) {
	d := view.Response{
		Err: err.Error(),
	}
	return json.Marshal(&d)
}
