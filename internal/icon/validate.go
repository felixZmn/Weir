package icon

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/image/webp"
)

const (
	maxIconBytes = 1_000_000
	maxIconSide  = 1024
)

// Validate sniffs a picture and returns its stored media type.
// The publisher's content type is ignored. SVG is accepted only as a static picture.
func Validate(body []byte) (string, error) {
	if len(body) == 0 {
		return "", errNotPicture
	}
	if len(body) > maxIconBytes {
		return "", errTooBig
	}
	switch {
	case bytes.HasPrefix(body, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}):
		return checkRaster(body, "image/png")
	case len(body) >= 3 && body[0] == 0xff && body[1] == 0xd8 && body[2] == 0xff:
		return checkRaster(body, "image/jpeg")
	case bytes.HasPrefix(body, []byte("GIF87a")) || bytes.HasPrefix(body, []byte("GIF89a")):
		return checkRaster(body, "image/gif")
	case len(body) >= 12 && bytes.Equal(body[0:4], []byte("RIFF")) && bytes.Equal(body[8:12], []byte("WEBP")):
		cfg, err := webp.DecodeConfig(bytes.NewReader(body))
		if err != nil {
			return "", errNotPicture
		}
		if tooBig(cfg.Width, cfg.Height) {
			return "", errTooBig
		}
		return "image/webp", nil
	case isICO(body):
		if err := checkICO(body); err != nil {
			return "", err
		}
		return "image/x-icon", nil
	default:
		return checkSVG(body)
	}
}

func checkRaster(body []byte, media string) (string, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil {
		return "", errNotPicture
	}
	if tooBig(cfg.Width, cfg.Height) {
		return "", errTooBig
	}
	return media, nil
}

func tooBig(w, h int) bool {
	if w <= 0 || h <= 0 {
		return true
	}
	if w > maxIconSide || h > maxIconSide {
		return true
	}
	return false
}

func isICO(body []byte) bool {
	return len(body) >= 6 && body[0] == 0 && body[1] == 0 && body[2] == 1 && body[3] == 0
}

// icoSide maps the ICO directory byte. Zero means 256.
func icoSide(b byte) int {
	if b == 0 {
		return 256
	}
	return int(b)
}

func checkICO(body []byte) error {
	count := int(binary.LittleEndian.Uint16(body[4:6]))
	if count < 1 {
		return errNotPicture
	}
	for i := 0; i < count; i++ {
		off := 6 + i*16
		if len(body) < off+16 {
			return errNotPicture
		}
		w := icoSide(body[off])
		h := icoSide(body[off+1])
		if w > maxIconSide || h > maxIconSide {
			return errTooBig
		}
		size := int(binary.LittleEndian.Uint32(body[off+8 : off+12]))
		start := int(binary.LittleEndian.Uint32(body[off+12 : off+16]))
		if size < 0 || start < 0 || start+size > len(body) {
			return errNotPicture
		}
		payload := body[start : start+size]
		if bytes.HasPrefix(payload, []byte{0x89, 'P', 'N', 'G'}) {
			cfg, err := pngConfig(payload)
			if err != nil {
				return errNotPicture
			}
			if tooBig(cfg.Width, cfg.Height) {
				return errTooBig
			}
		}
	}
	return nil
}

func pngConfig(payload []byte) (image.Config, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(payload))
	return cfg, err
}

var svgReject = map[string]bool{
	"script": true, "foreignobject": true, "iframe": true, "embed": true,
	"object": true, "image": true, "use": true, "animate": true,
	"animatetransform": true, "animatemotion": true, "set": true,
}

func checkSVG(body []byte) (string, error) {
	trim := bytes.TrimSpace(body)
	if len(trim) == 0 || trim[0] != '<' {
		return "", errNotPicture
	}
	if !utf8.Valid(body) {
		return "", errNotPicture
	}
	lower := bytes.ToLower(body)
	if bytes.Contains(lower, []byte("<!doctype")) || bytes.Contains(lower, []byte("<!entity")) {
		return "", errNotPicture
	}
	dec := xml.NewDecoder(bytes.NewReader(body))
	dec.CharsetReader = func(charset string, input io.Reader) (io.Reader, error) {
		if strings.EqualFold(charset, "utf-8") || charset == "" {
			return input, nil
		}
		return nil, io.ErrUnexpectedEOF
	}
	dec.Entity = xml.HTMLEntity
	seenRoot := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", errNotPicture
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		name := strings.ToLower(start.Name.Local)
		if !seenRoot {
			if name != "svg" {
				return "", errNotPicture
			}
			seenRoot = true
		}
		if svgReject[name] {
			return "", errNotPicture
		}
		for _, a := range start.Attr {
			key := strings.ToLower(a.Name.Local)
			val := strings.TrimSpace(a.Value)
			if strings.HasPrefix(key, "on") {
				return "", errNotPicture
			}
			if key == "style" {
				s := strings.ToLower(val)
				if strings.Contains(s, "url(") || strings.Contains(s, "expression(") {
					return "", errNotPicture
				}
			}
			if key == "href" || key == "src" {
				if val != "" && !strings.HasPrefix(val, "#") {
					return "", errNotPicture
				}
			}
			if name == "svg" && (key == "width" || key == "height") {
				if n, ok := pixelSize(val); ok && n > maxIconSide {
					return "", errTooBig
				}
			}
		}
	}
	if !seenRoot {
		return "", errNotPicture
	}
	return "image/svg+xml", nil
}

func pixelSize(v string) (int, bool) {
	v = strings.TrimSpace(strings.ToLower(v))
	v = strings.TrimSuffix(v, "px")
	if v == "" || strings.Contains(v, "%") || strings.ContainsAny(v, "abcdefghijklmnopqrstuvwxyz") {
		return 0, false
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0, false
	}
	return int(f), true
}

type pictureError string

func (e pictureError) Error() string { return string(e) }

const (
	errNotPicture pictureError = "not a picture"
	errTooBig     pictureError = "picture too big"
)
