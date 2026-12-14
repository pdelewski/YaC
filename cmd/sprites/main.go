// Command sprites generates the campaign's pictures with Google's Gemini
// image models ("Nano Banana"): unit sprites for the army counters and
// technology icons (on a flat magenta background that is keyed out, then
// trimmed and scaled to transparent PNGs), event illustrations and the
// screens' banners (resized JPEGs). The catalogue is in catalog.go; each set
// goes to web/campaign/img/<set>/ with an index.json listing what exists.
//
//	GEMINI_API_KEY="$(cat ~/.config/gemini/api_key)" go run ./cmd/sprites -set units -only GER_armour,SOV_armour
//
// Each image is a paid API call, so an image whose raw original is already
// in -raw is not generated again unless -force is given. -ref passes an
// approved image as a style reference; with -process the raw images are
// only re-processed (no API calls).
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

func main() {
	model := flag.String("model", "gemini-3-pro-image", "Gemini image model")
	setName := flag.String("set", "units", "the set to make: "+strings.Join(setNames(), ", ")+" or all")
	only := flag.String("only", "", "comma-separated image ids (default: the whole set)")
	outRoot := flag.String("out", "web/campaign/img", "output directory; each set gets a folder of its own")
	rawRoot := flag.String("raw", ".cache/sprites", "directory for the raw images (kept out of git)")
	ref := flag.String("ref", "", "an image to pass as a style reference")
	process := flag.Bool("process", false, "only re-process the raw images; no API calls")
	force := flag.Bool("force", false, "generate again even when the raw image exists")
	jobs := flag.Int("j", 4, "images generated at the same time")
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
	var chosen []*set
	for _, st := range sets {
		if *setName == "all" || st.Name == *setName {
			chosen = append(chosen, st)
		}
	}
	if len(chosen) == 0 {
		log.Fatalf("no set %q", *setName)
	}
	type job struct {
		st *set
		it item
	}
	var todo []job
	for _, st := range chosen {
		for _, d := range []string{filepath.Join(*outRoot, st.Name), filepath.Join(*rawRoot, st.Name)} {
			if err := os.MkdirAll(d, 0o755); err != nil {
				log.Fatal(err)
			}
		}
		for _, it := range st.Items {
			if len(want) == 0 || want[it.ID] {
				todo = append(todo, job{st, it})
			}
		}
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	paid := 0
	sem := make(chan struct{}, max(1, *jobs))
	for _, j := range todo {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			rawPath := filepath.Join(*rawRoot, j.st.Name, j.it.ID+".png")
			_, statErr := os.Stat(rawPath)
			if !*process && (*force || statErr != nil) {
				t0 := time.Now()
				img, err := generateRetry(key, *model, fmt.Sprintf(j.st.Style, j.it.Subject), refImg, j.st.Aspect)
				if err != nil {
					log.Printf("%s/%s: %v", j.st.Name, j.it.ID, err)
					return
				}
				if err := os.WriteFile(rawPath, img, 0o644); err != nil {
					log.Fatal(err)
				}
				mu.Lock()
				paid++
				mu.Unlock()
				log.Printf("%s/%s: generated in %.1fs", j.st.Name, j.it.ID, time.Since(t0).Seconds())
			}
			out := filepath.Join(*outRoot, j.st.Name, j.it.ID+j.st.ext())
			var err error
			if j.st.Key {
				err = processFile(rawPath, out, j.st.Size, j.st.Despill || despillItems[j.it.ID])
			} else {
				err = resizeFile(rawPath, out, j.st.Size)
			}
			if err != nil {
				log.Printf("%s/%s: %v", j.st.Name, j.it.ID, err)
			}
		}()
	}
	wg.Wait()
	// index.json lists the pictures there are, so the page asks only for those.
	for _, st := range chosen {
		files, _ := filepath.Glob(filepath.Join(*outRoot, st.Name, "*"+st.ext()))
		ids := []string{}
		for _, f := range files {
			ids = append(ids, strings.TrimSuffix(filepath.Base(f), st.ext()))
		}
		idx, _ := json.Marshal(ids)
		if err := os.WriteFile(filepath.Join(*outRoot, st.Name, "index.json"), idx, 0o644); err != nil {
			log.Fatal(err)
		}
		log.Printf("%s: %d pictures", st.Name, len(ids))
	}
	log.Printf("%d images generated (paid calls)", paid)
}

// resizeFile scales a picture to size pixels wide and writes it as a JPEG.
func resizeFile(in, out string, size int) error {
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
	scale := math.Min(1, float64(size)/float64(b.Dx()))
	dw, dh := max(1, int(float64(b.Dx())*scale)), max(1, int(float64(b.Dy())*scale))
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		y0, y1 := int(float64(y)/scale), min(b.Dy(), int(math.Ceil(float64(y+1)/scale)))
		for x := 0; x < dw; x++ {
			x0, x1 := int(float64(x)/scale), min(b.Dx(), int(math.Ceil(float64(x+1)/scale)))
			var sr, sg, sb, n float64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					r, g, bl, _ := src.At(b.Min.X+xx, b.Min.Y+yy).RGBA()
					sr += float64(r >> 8)
					sg += float64(g >> 8)
					sb += float64(bl >> 8)
					n++
				}
			}
			dst.Set(x, y, color.RGBA{uint8(sr / n), uint8(sg / n), uint8(sb / n), 255})
		}
	}
	o, err := os.Create(out)
	if err != nil {
		return err
	}
	defer o.Close()
	return jpeg.Encode(o, dst, &jpeg.Options{Quality: 84})
}

// generateRetry waits out the per-minute request limit (HTTP 429, which is
// not charged) and tries again.
func generateRetry(key, model, prompt string, ref []byte, aspect string) ([]byte, error) {
	for try := 0; ; try++ {
		img, err := generate(key, model, prompt, ref, aspect)
		if err == nil || try >= 8 || !strings.Contains(err.Error(), "RESOURCE_EXHAUSTED") {
			return img, err
		}
		wait := 30 * time.Second
		if m := retryIn.FindStringSubmatch(err.Error()); m != nil {
			if f, perr := strconv.ParseFloat(m[1], 64); perr == nil {
				wait = time.Duration(f*float64(time.Second)) + 2*time.Second
			}
		}
		time.Sleep(wait)
	}
}

var retryIn = regexp.MustCompile(`retry in ([\d.]+)s`)

// generate asks the model for one image and returns its bytes.
func generate(key, model, prompt string, ref []byte, aspect string) ([]byte, error) {
	parts := []map[string]any{{"text": prompt}}
	if ref != nil {
		parts = append(parts,
			map[string]any{"inlineData": map[string]string{"mimeType": http.DetectContentType(ref), "data": base64.StdEncoding.EncodeToString(ref)}},
			map[string]any{"text": "The attached image is a style reference only: match its painting style, lighting and camera angle. Do not copy its subject or any part of it into the new image; draw only what is described above."})
	}
	body, _ := json.Marshal(map[string]any{
		"contents":         []any{map[string]any{"parts": parts}},
		"generationConfig": map[string]any{"responseModalities": []string{"IMAGE"}, "imageConfig": map[string]string{"aspectRatio": aspect}},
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
func processFile(in, out string, size int, despill bool) error {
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
	// The model's magenta is not always pure: measure it along the border
	// and scale the key so that colour counts as full background.
	var bgM, nb float64
	for i := 0; i < w; i += 4 {
		for _, y := range []int{1, h - 2} {
			r16, g16, b16, _ := src.At(b.Min.X+i, b.Min.Y+y).RGBA()
			bgM += math.Min(float64(r16>>8), float64(b16>>8)) - float64(g16>>8)
			nb++
		}
	}
	gain := math.Max(1, math.Min(2.6, 230/math.Max(bgM/nb, 1)))
	rgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	minX, minY, maxX, maxY := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r16, g16, b16, _ := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			r, g, bb := float64(r16>>8), float64(g16>>8), float64(b16>>8)
			// Magenta-ness: red and blue high, green low.
			m := (math.Min(r, bb) - g) * gain
			a := 1.0
			switch {
			case m > 150:
				a = 0
			case m > 60:
				a = 1 - (m-60)/90
			}
			// Remove the magenta spill from the edges.
			if a < 1 && a > 0 {
				lim := g + (math.Min(r, bb)-g)*0.35/gain
				r, bb = math.Min(r, lim+20), math.Min(bb, lim)
			}
			if despill && a > 0 {
				// Neutralise a magenta cast: red and blue above green.
				if ex := math.Min(r, bb) - g; ex > 0 {
					r, bb = r-ex, bb-ex
				}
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
