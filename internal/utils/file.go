package utils

import wasmplugin "github.com/SuperBotForge/sdk/go-sdk"

func IsImageOrScan(f *wasmplugin.FileRef) bool {
	switch f.MIMEType {
	case "image/jpeg",
		"image/jpg",
		"image/png",
		"image/webp",
		"image/heic",
		"image/heif",
		"application/pdf":
		return true
	}
	return false
}
