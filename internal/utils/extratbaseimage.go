package utils

import (
	"strings"
)

func ExtractBaseImage(image string) string {
	if strings.Contains(image, "@sha256:") {
		return strings.Split(image, "@sha256:")[0]
	}
	return image
}
