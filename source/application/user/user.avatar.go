package user

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/jpeg"
	_ "image/png"
	"sync"

	"golang.org/x/image/draw"

	"app/source/dependencies/exception"
	"app/source/language"
)

const (
	maxAvatarBytes  = 10 << 20
	maxAvatarPixels = 25_000_000
	avatarSize      = 256
)

var drawing sync.Mutex

func drawAvatar(file []byte) ([]byte, error) {
	header, format, err := image.DecodeConfig(bytes.NewReader(file))
	pixels := header.Width * header.Height
	if err != nil || format != "jpeg" && format != "png" || pixels == 0 || pixels > maxAvatarPixels {
		return nil, exception.BadRequest(language.PictureInvalid)
	}

	drawing.Lock()
	defer drawing.Unlock()

	photo, _, err := image.Decode(bytes.NewReader(file))
	if err != nil {
		return nil, exception.BadRequest(language.PictureInvalid)
	}
	var out bytes.Buffer
	err = jpeg.Encode(&out, turn(cropToSquare(photo), orientation(file)), &jpeg.Options{Quality: 85})
	return out.Bytes(), err
}

func cropToSquare(photo image.Image) *image.RGBA {
	bounds := photo.Bounds()
	side := min(bounds.Dx(), bounds.Dy())
	corner := bounds.Min.Add(image.Pt((bounds.Dx()-side)/2, (bounds.Dy()-side)/2))

	size := min(side, avatarSize)
	square := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(square, square.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(square, square.Bounds(), photo, image.Rectangle{Min: corner, Max: corner.Add(image.Pt(side, side))}, draw.Over, nil)
	return square
}

func turn(square *image.RGBA, orientation int) *image.RGBA {
	last := square.Bounds().Dx() - 1
	turned := image.NewRGBA(square.Bounds())
	for y := range last + 1 {
		for x := range last + 1 {
			fromX, fromY := x, y
			switch orientation {
			case 5, 6, 7, 8:
				fromX, fromY = y, x
			}
			switch orientation {
			case 2, 3, 7, 8:
				fromX = last - fromX
			}
			switch orientation {
			case 3, 4, 6, 7:
				fromY = last - fromY
			}
			turned.SetRGBA(x, y, square.RGBAAt(fromX, fromY))
		}
	}
	return turned
}

func orientation(file []byte) int {
	const startOfScan, cameraData = 0xda, 0xe1
	for at := 2; at+4 <= len(file) && file[at] == 0xff && file[at+1] != startOfScan; {
		if details, found := bytes.CutPrefix(file[at+4:], []byte("Exif\x00\x00")); found && file[at+1] == cameraData {
			return readOrientation(details)
		}
		at += 2 + int(binary.BigEndian.Uint16(file[at+2:]))
	}
	return 1
}

func readOrientation(details []byte) int {
	const orientationTag, entrySize = 0x0112, 12
	if len(details) < 8 {
		return 1
	}
	var order binary.ByteOrder = binary.LittleEndian
	if details[0] == 'M' {
		order = binary.BigEndian
	}
	entries := int(order.Uint32(details[4:]))
	if entries+2 > len(details) {
		return 1
	}
	for i := range int(order.Uint16(details[entries:])) {
		at := entries + 2 + i*entrySize
		if at+entrySize > len(details) {
			return 1
		}
		if order.Uint16(details[at:]) == orientationTag {
			return int(order.Uint16(details[at+8:]))
		}
	}
	return 1
}
