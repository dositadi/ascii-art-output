package config

import (
	"fmt"
	"os"
	s "output/internal/art_handlers"
	m "output/pkg/models"
	h "output/pkg/utils"
	"strings"
)

type App struct {
	Sketcher Sketcher
}

func (a *App) GetInput() (string, string, string, *m.Error) {
	if len(os.Args) < 2 {
		return "", "", "", &m.Error{
			Error:  h.ERR,
			Detail: h.ERRDETAIL,
		}
	}

	args := os.Args[1:]

	if len(args) < 3 || len(args) > 3 {
		return "", "", "", &m.Error{
			Error:  h.MULTI_INPUT_ERR,
			Detail: h.MULTI_INPUT_ERR_DETAIL,
		}
	}

	if !strings.Contains(args[0], "--output=") {
		fmt.Println(true)
		return "", "", "", &m.Error{
			Error:  h.MULTI_INPUT_ERR,
			Detail: h.MULTI_INPUT_ERR_DETAIL,
		}
	}

	output := strings.TrimPrefix(args[0], "--output=")
	input := args[1]
	banner := args[2]
	return input, output, banner, nil
}

func (a *App) Run() {
	sketcher := s.CreateNewSketcher()

	input, output, banner, err := a.GetInput()
	if err != nil {
		h.PrintError(*err)
	}

	artist := NewSketcher(sketcher, input, output, banner)

	artist.SkillIt()
}
