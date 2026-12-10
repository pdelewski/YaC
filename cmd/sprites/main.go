// Command sprites generates the unit pictures for the campaign map's army
// counters with Google's Gemini image models ("Nano Banana"), keys out the
// flat magenta background, trims and scales them, and writes transparent
// PNGs to web/campaign/img/units/<id>.png.
//
//	GEMINI_API_KEY="$(cat ~/.config/gemini/api_key)" go run ./cmd/sprites -only GER_armour,SOV_armour
//
// Each image is a paid API call. -raw keeps the original images; -ref
// passes an approved sprite as a style reference so the set matches; with
// -process the raw images are only re-processed (no API calls).
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// sprite: one unit picture. Subject is what is drawn; the style is shared.
type sprite struct {
	ID      string
	Subject string
}

var sprites = []sprite{
	{"GER_infantry", "a German Wehrmacht rifleman of 1941 in a field-grey uniform and M35 steel helmet, carrying a Kar98k rifle, marching"},
	{"GER_armour", "a German Panzer III medium tank of 1941 in dark grey paint, with a short 50 mm gun"},
	{"SOV_infantry", "a Soviet Red Army rifleman of 1941 in a khaki gymnastyorka tunic and SSh-40 steel helmet, carrying a Mosin-Nagant rifle, marching"},
	{"SOV_armour", "a Soviet T-34 model 1941 medium tank in olive-green paint: a low hull with steeply sloped armour all round, a small cast turret set far forward with a 76 mm gun, five large rubber-rimmed road wheels on each side (Christie suspension, no return rollers) and wide tracks"},
	{"POL_infantry", "a Polish Army infantryman of 1939 in a khaki uniform and wz. 31 steel helmet, carrying a Mauser rifle, marching"},
	{"POL_armour", "a Polish 7TP light tank of 1939: a small, boxy, riveted tank, much smaller than a medium tank, with one small round turret carrying a short 37 mm gun, a raised engine deck, and Vickers-style suspension of small road wheels paired in bogies with leaf springs; painted in three-colour camouflage of green, sand and brown"},
}

const style = `Create a single game sprite of %s.
Style: a painted, semi-realistic tabletop-miniature look for a Second World War grand strategy game; muted period colours; soft light from the upper left; crisp clean silhouette.
Composition: side view facing right, slight three-quarter angle from above; the whole subject visible, centred, filling about 80%% of the frame with a margin all round.
Background: solid flat pure magenta (#FF00FF) everywhere around the subject — no ground, no cast shadow, no gradient, no scenery.
No text, no letters, no numbers, no border, no frame, no national insignia or political symbols.`

func main() {
	model := flag.String("model", "gemini-3-pro-image", "Gemini image model")
	only := flag.String("only", "", "comma-separated sprite ids (default: all)")
	out := flag.String("out", "web/campaign/img/units", "output directory for the processed PNGs")
	raw := flag.String("raw", ".cache/sprites", "directory for the raw images (kept out of git)")
	ref := flag.String("ref", "", "a sprite image to pass as a style reference")
	size := flag.Int("size", 128, "the longer side of the processed sprite, in pixels")
	process := flag.Bool("process", false, "only re-process the raw images; no API calls")
	flag.Parse()
	want := map[string]bool{}
	for id := range strings.SplitSeq(*only, ",") {
		if id = strings.TrimSpace(id); id != "" {
			want[id] = true
		}
	}
	key := os.Getenv("GEMINI_API_KEY")
	if key == "" && !*process {
		log.Fatal("GEMINI_API_KEY is not set")
	}
	var refImg []byte
	if *ref != "" {
		b, err := os.ReadFile(*ref)
		if err != nil {
			log.Fatal(err)
		}
		refImg = b
	}
	for _, d := range []string{*out, *raw} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			log.Fatal(err)
		}
	}
	for _, s := range sprites {
		if len(want) > 0 && !want[s.ID] {
			continue
		}
		rawPath := filepath.Join(*raw, s.ID+".png")
		if !*process {
			t0 := time.Now()
			img, err := generate(key, *model, fmt.Sprintf(style, s.Subject), refImg)
			if err != nil {
				log.Printf("%s: %v", s.ID, err)
				continue
			}
			if err := os.WriteFile(rawPath, img, 0o644); err != nil {
				log.Fatal(err)
			}
			log.Printf("%s: generated in %.1fs", s.ID, time.Since(t0).Seconds())
		}
		if err := processFile(rawPath, filepath.Join(*out, s.ID+".png"), *size); err != nil {
			log.Printf("%s: %v", s.ID, err)
		}
	}
	// index.json lists the sprites there are, so the map asks only for those.
	files, _ := filepath.Glob(filepath.Join(*out, "*.png"))
	ids := []string{}
	for _, f := range files {
		ids = append(ids, strings.TrimSuffix(filepath.Base(f), ".png"))
	}
	idx, _ := json.Marshal(ids)
	if err := os.WriteFile(filepath.Join(*out, "index.json"), idx, 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("index.json: %d sprites", len(ids))
}

// generate asks the model for one image and returns its bytes.
func generate(key, model, prompt string, ref []byte) ([]byte, error) {
	parts := []map[string]any{{"text": prompt}}
	if ref != nil {
		parts = append(parts,
			map[string]any{"inlineData": map[string]string{"mimeType": http.DetectContentType(ref), "data": base64.StdEncoding.EncodeToString(ref)}},
			map[string]any{"text": "The attached image is a style reference only: match its painting style, lighting and camera angle. Do not copy its subject or any part of it into the new image; draw only the subject described above, alone on the magenta background."})
	}
	body, _ := json.Marshal(map[string]any{
		"contents":         []any{map[string]any{"parts": parts}},
		"generationConfig": map[string]any{"responseModalities": []string{"IMAGE"}, "imageConfig": map[string]string{"aspectRatio": "1:1"}},
	})
	req, _ := http.NewRequest("POST", "https://generativelanguage.googleapis.com/v1beta/models/"+model+":generateContent", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", key)
	cl := &http.Client{Timeout: 3 * time.Minute}
	resp, err := cl.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var r struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text       string `json:"text"`
					InlineData *struct {
						MimeType string `json:"mimeType"`
						Data     string `json:"data"`
					} `json:"inlineData"`
				} `json:"parts"`
			} `json:"content"`
			FinishReason string `json:"finishReason"`
		} `json:"candidates"`
		Error *struct {
			Code    int    `json:"code"`
			Status  string `json:"status"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("HTTP %d: %.300s", resp.StatusCode, data)
	}
	if r.Error != nil {
		return nil, fmt.Errorf("%d %s: %s", r.Error.Code, r.Error.Status, r.Error.Message)
	}
	if len(r.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates: %.300s", data)
	}
	c := r.Candidates[0]
	for _, p := range c.Content.Parts {
		if p.InlineData != nil {
			return base64.StdEncoding.DecodeString(p.InlineData.Data)
		}
	}
	return nil, fmt.Errorf("no image (finish: %s)", c.FinishReason)
}

// processFile keys out the magenta background, trims to the subject and
// scales it so the longer side is size pixels.
func processFile(in, out string, size int) error {
	f, err := os.Open(in)
	if err != nil {
		return err
	}
	src, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		return err
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	rgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	minX, minY, maxX, maxY := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r16, g16, b16, _ := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			r, g, bb := float64(r16>>8), float64(g16>>8), float64(b16>>8)
			// Magenta-ness: red and blue high, green low.
			m := math.Min(r, bb) - g
			a := 1.0
			switch {
			case m > 150:
				a = 0
			case m > 60:
				a = 1 - (m-60)/90
			}
			// Remove the magenta spill from the edges.
			if a < 1 && a > 0 {
				lim := g + (math.Min(r, bb)-g)*0.35
				r, bb = math.Min(r, lim+20), math.Min(bb, lim)
			}
			al := uint8(math.Round(a * 255))
			rgba.SetNRGBA(x, y, color.NRGBA{uint8(r), uint8(g), uint8(bb), al})
			if al > 40 {
				minX, minY = min(minX, x), min(minY, y)
				maxX, maxY = max(maxX, x), max(maxY, y)
			}
		}
	}
	if maxX < 0 {
		return fmt.Errorf("nothing left after keying")
	}
	cw, ch := maxX-minX+1, maxY-minY+1
	scale := float64(size) / float64(max(cw, ch))
	if scale > 1 {
		scale = 1
	}
	dw, dh := max(1, int(math.Round(float64(cw)*scale))), max(1, int(math.Round(float64(ch)*scale)))
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	// Box filter with premultiplied alpha.
	for y := 0; y < dh; y++ {
		y0, y1 := minY+int(float64(y)/scale), minY+int(math.Ceil(float64(y+1)/scale))
		for x := 0; x < dw; x++ {
			x0, x1 := minX+int(float64(x)/scale), minX+int(math.Ceil(float64(x+1)/scale))
			var sr, sg, sb, sa, n float64
			for yy := y0; yy < min(y1, maxY+1); yy++ {
				for xx := x0; xx < min(x1, maxX+1); xx++ {
					c := rgba.NRGBAAt(xx, yy)
					al := float64(c.A) / 255
					sr += float64(c.R) * al
					sg += float64(c.G) * al
					sb += float64(c.B) * al
					sa += al
					n++
				}
			}
			if n == 0 || sa == 0 {
				continue
			}
			dst.SetNRGBA(x, y, color.NRGBA{uint8(sr / sa), uint8(sg / sa), uint8(sb / sa), uint8(math.Round(sa / n * 255))})
		}
	}
	o, err := os.Create(out)
	if err != nil {
		return err
	}
	defer o.Close()
	return png.Encode(o, dst)
}
