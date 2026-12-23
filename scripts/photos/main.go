package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/buckket/go-blurhash"
	"github.com/kolesa-team/go-webp/encoder"
	"github.com/kolesa-team/go-webp/webp"
	"go.mattglei.ch/timber"
	"golang.org/x/image/draw"
)

const (
	PHOTOS_FOLDER = "../../static/photos"

	// larger photos take browsers so long to decode that they show up blank while scrolling
	MAX_SIZE = 2400
	QUALITY  = 80
)

var files = []string{
	"ritracing.webp",
	"a4.webp",
	"quinn.webp",
	"mtb2.webp",
	"eye.webp",
	"spider.webp",
	"up.webp",
	"cadillac.webp",
	"ladybug.webp",
	"rocky8.webp",
	"clarkson.webp",
	"motorcycle.webp",
	"mtb1.webp",
	"nyc.webp",
	"hayhay.webp",
	"pete.webp",
	"eggBeach.webp",
	"fox.webp",
	"flower.webp",
	"fog.webp",
	"boat.webp",
	"pete2.webp",
	"bug.webp",
	"porsche.webp",
}

type photo struct {
	name     string
	filename string
	path     string
	blurdata string
	width    int
	height   int
}

func main() {
	timber.Timezone(time.Local)
	timber.TimeFormat("03:04:05")

	photos := []photo{}
	for _, file := range files {
		path := filepath.Join(PHOTOS_FOLDER, file)
		reader, err := os.Open(path)
		if err != nil {
			timber.Fatal(err, "failed to read image:", file)
		}
		defer reader.Close()

		img, err := webp.Decode(reader, nil)
		if err != nil {
			timber.Fatal(err, "parsing webp failed for", file)
		}
		if max(img.Bounds().Dx(), img.Bounds().Dy()) > MAX_SIZE {
			img = shrink(img)
			err = save(path, img)
			if err != nil {
				timber.Fatal(err, "saving smaller version failed for", file)
			}
			timber.Done("shrunk", file)
		}
		var (
			width      = img.Bounds().Dx()
			height     = img.Bounds().Dy()
			components = 2
		)
		blurData, err := blurhash.Encode(components, components, img)
		if err != nil {
			timber.Fatal(err, "creating blur data for", file, "failed")
		}

		scaleDownFactor := 200
		blurImage, err := blurhash.Decode(
			blurData,
			width/scaleDownFactor,
			height/scaleDownFactor,
			1,
		)
		if err != nil {
			timber.Fatal(err, "Encoding blurhash data to img failed for", file)
		}
		blurImageOut := new(bytes.Buffer)
		err = png.Encode(blurImageOut, blurImage)
		if err != nil {
			timber.Fatal(err, "Writing data to PNG failed", file)
		}
		base64BlurData := base64.StdEncoding.EncodeToString(blurImageOut.Bytes())

		photos = append(
			photos, photo{
				filename: file,
				name:     strings.TrimSuffix(file, ".webp"),
				path:     fmt.Sprintf("/photos/%s", file),
				blurdata: base64BlurData,
				height:   height,
				width:    width,
			},
		)
		timber.Done("processed", file)
	}

	code := "const photoData: Photo[] = ["
	for _, photo := range photos {
		code = fmt.Sprintf(
			"%s{src:'/photos/%s',alt:'%s',placeholder:'%s',width:%d,height:%d},",
			code,
			photo.filename,
			photo.name,
			photo.blurdata,
			photo.width,
			photo.height,
		)
	}
	code = fmt.Sprintf("%s];", strings.TrimRight(code, ","))
	err := clipboard.WriteAll(code)
	if err != nil {
		timber.Fatal(err, "failed to write code to clipboard")
	}
	timber.Done("code copied to clipboard")
}

func shrink(img image.Image) image.Image {
	var (
		width  = img.Bounds().Dx()
		height = img.Bounds().Dy()
		size   = max(width, height)
		small  = image.NewNRGBA(image.Rect(0, 0, width*MAX_SIZE/size, height*MAX_SIZE/size))
	)
	draw.CatmullRom.Scale(small, small.Bounds(), img, img.Bounds(), draw.Src, nil)
	return small
}

func save(path string, img image.Image) error {
	options, err := encoder.NewLossyEncoderOptions(encoder.PresetPhoto, QUALITY)
	if err != nil {
		return fmt.Errorf("creating encoder options: %w", err)
	}

	var out bytes.Buffer
	err = webp.Encode(&out, img, options)
	if err != nil {
		return fmt.Errorf("encoding webp: %w", err)
	}

	err = os.WriteFile(path, out.Bytes(), 0o644)
	if err != nil {
		return fmt.Errorf("writing file: %w", err)
	}
	return nil
}
