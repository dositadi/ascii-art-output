package arthandlers

import (
	"fmt"
	"os"
	m "output/pkg/models"
	h "output/pkg/utils"
)

func (s *Sketcher) WriteToOutput(input []string, filepath string) *m.Error {
	path := fmt.Sprintf("outputs/%s", filepath)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return &m.Error{
			Error:  h.SERVER_ERR,
			Detail: h.SERVER_ERR_DETAIL,
		}
	}

	for _, line := range input {
		_, err2 := file.WriteString(line + "\n")
		if err2 != nil {
			return &m.Error{
				Error:  h.SERVER_ERR,
				Detail: h.SERVER_ERR_DETAIL,
			}
		}
	}
	return nil
}
