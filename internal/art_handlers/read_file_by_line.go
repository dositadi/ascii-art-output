package arthandlers

import (
	"bufio"
	"os"
	m "output/pkg/models"
	h "output/pkg/utils"
)

func (s *Sketcher) ReadFileByLine(startLine int, banner string) ([]string, *m.Error) {
	var filePath string

	switch banner {
	case "standard":
		filePath = "asset/standard.txt"
	case "shadow":
		filePath = "asset/shadow.txt"
	case "thinkertoy":
		filePath = "asset/thinker_toy.txt"
	}

	file, err := os.Open(filePath)
	if err != nil {
		return nil, &m.Error{
			Error:  h.SERVER_ERR,
			Detail: h.SERVER_ERR_DETAIL,
		}
	}

	defer file.Close()

	var asciiArt []string

	scanner := bufio.NewScanner(file)

	currentLine := 1

	stopLine := startLine + 8

	for scanner.Scan() {
		if currentLine >= startLine && currentLine <= stopLine {
			asciiArt = append(asciiArt, scanner.Text())
		} else if currentLine > stopLine {
			break
		}
		currentLine++
	}

	if err := scanner.Err(); err != nil {
		return nil, &m.Error{
			Error:  h.SERVER_ERR,
			Detail: h.SERVER_ERR_DETAIL,
		}
	}
	return asciiArt, nil
}
