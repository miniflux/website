// Command screenshots takes the Miniflux screenshots used on the website.
//
// It starts a throwaway Miniflux instance with Docker Compose, subscribes it to
// made-up feeds served from ./sites, and captures each screen in light and dark
// mode with a local Chrome or Chromium. Each screen is written to the output
// directory as <name>.png and <name>-dark.png.
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	miniflux "miniflux.app/v2/client"
)

const (
	adminUsername = "admin"
	adminPassword = "screenshots"

	// Screenshots are taken at twice their CSS size so they stay sharp on
	// high-density displays. The website displays them at half their pixel size.
	deviceScaleFactor = 2
)

type subscription struct {
	category     string
	feedURL      string
	rewriteRules string
}

var subscriptions = []subscription{
	{category: "Engineering", feedURL: "http://copperkettle.example/feed.xml"},
	{category: "Science", feedURL: "http://orbitalnotes.example/feed.xml"},
	{category: "Open Source", feedURL: "http://patchqueue.example/feed.xml"},
	{category: "Design", feedURL: "http://pixelgrid.example/feed.xml"},
	{category: "Food", feedURL: "http://sourdoughdiaries.example/feed.xml"},
	{category: "Comics", feedURL: "http://stickandink.example/feed.xml", rewriteRules: "add_image_title"},
	{category: "Podcasts", feedURL: "http://fieldrecordings.example/feed.xml"},
}

// Entries referenced by the screenshots, by title.
const (
	articleTitle = "Spotting the Galilean moons with a pair of binoculars"
	comicTitle   = "Inbox Zero"
	podcastTitle = "Episode 42: Listening to the dawn chorus"
	starredTitle = "We replaced our job queue with a single Postgres table"
)

// podcastEpisode is the audio attachment of the podcast entry, generated at
// run time. Its length only matters for the duration shown by the player.
const (
	podcastEpisode         = "sites/fieldrecordings.example/episodes/dawn-chorus.wav"
	podcastEpisodeDuration = 12*time.Minute + 37*time.Second
)

// fixture holds the IDs that screenshot URLs depend on.
type fixture struct {
	articleID int64
	comicID   int64
	podcastID int64
}

type screenshot struct {
	name   string
	width  int64
	height int64
	mobile bool
	path   func(fixture) string
	// keys are typed after the page loads, e.g. keyboard shortcuts.
	keys string
	// clip lists CSS selectors whose combined bounding box is captured,
	// extended to the full viewport width. Empty captures the viewport.
	clip []string
}

var screenshots = []screenshot{
	{
		name:  "overview",
		width: 900, height: 900,
		path: func(fixture) string { return "/unread" },
		clip: []string{"body > header", ".items .item:nth-child(-n+4)"},
	},
	{
		name:  "entry_view",
		width: 900, height: 800,
		path: func(f fixture) string { return fmt.Sprintf("/unread/entry/%d", f.articleID) },
		clip: []string{".entry-header", ".entry-content > p:nth-of-type(-n+2)"},
	},
	{
		name:  "feeds",
		width: 900, height: 900,
		path: func(fixture) string { return "/feeds" },
		clip: []string{".page-header", ".items .item:nth-child(-n+4)"},
	},
	{
		name:  "podcast",
		width: 900, height: 900,
		path: func(f fixture) string { return fmt.Sprintf("/unread/entry/%d", f.podcastID) },
		clip: []string{".entry-header", ".enclosure-audio"},
	},
	{
		name:  "keyboard-navigation",
		width: 900, height: 620,
		path: func(fixture) string { return "/unread" },
		keys: "jj",
		clip: []string{".items .item:nth-child(-n+3)"},
	},
	{
		name:  "mobile-view",
		width: 390, height: 760,
		mobile: true,
		path:   func(fixture) string { return "/unread" },
	},
	{
		name:  "comics",
		width: 900, height: 800,
		path: func(f fixture) string { return fmt.Sprintf("/unread/entry/%d", f.comicID) },
		clip: []string{".entry-header", ".entry-content"},
	},
}

func main() {
	outputDir := flag.String("output", "../../static/images", "directory where screenshots are written")
	port := flag.Int("port", 18080, "local port for the Miniflux instance")
	keep := flag.Bool("keep", false, "leave the Miniflux instance running afterwards")
	only := flag.String("only", "", "comma-separated list of screenshot names to take (default: all)")
	flag.Parse()

	if err := run(*outputDir, *port, *keep, *only); err != nil {
		log.Fatal(err)
	}
}

func run(outputDir string, port int, keep bool, only string) error {
	if err := renderFeeds("sites"); err != nil {
		return err
	}
	if err := writeSilentWAV(podcastEpisode, podcastEpisodeDuration); err != nil {
		return err
	}

	baseURL := fmt.Sprintf("http://localhost:%d", port)
	os.Setenv("MINIFLUX_PORT", fmt.Sprint(port))

	log.Println("Starting Miniflux")
	if err := compose("up", "--detach", "--wait", "--quiet-pull"); err != nil {
		return err
	}
	if keep {
		log.Printf("Miniflux is running at %s (%s / %s)", baseURL, adminUsername, adminPassword)
	} else {
		defer func() {
			log.Println("Stopping Miniflux")
			if err := compose("down", "--volumes"); err != nil {
				log.Print(err)
			}
		}()
	}

	f, err := seed(miniflux.NewClient(baseURL, adminUsername, adminPassword))
	if err != nil {
		return err
	}

	selected := screenshots
	if only != "" {
		selected = nil
		for _, s := range screenshots {
			for _, name := range strings.Split(only, ",") {
				if s.name == name {
					selected = append(selected, s)
				}
			}
		}
	}

	return capture(baseURL, outputDir, f, selected)
}

// renderFeeds renders every sites/*/feed.xml.tmpl to feed.xml, with
// publication dates relative to the current time.
func renderFeeds(dir string) error {
	now := time.Now()
	funcs := template.FuncMap{
		"ago": func(s string) (string, error) {
			d, err := time.ParseDuration(s)
			if err != nil {
				return "", err
			}
			return now.Add(-d).Format(time.RFC1123Z), nil
		},
	}

	templates, err := filepath.Glob(filepath.Join(dir, "*", "feed.xml.tmpl"))
	if err != nil {
		return err
	}
	for _, name := range templates {
		tmpl, err := template.New(filepath.Base(name)).Funcs(funcs).ParseFiles(name)
		if err != nil {
			return err
		}
		out, err := os.Create(strings.TrimSuffix(name, ".tmpl"))
		if err != nil {
			return err
		}
		if err := tmpl.Execute(out, nil); err != nil {
			out.Close()
			return fmt.Errorf("%s: %w", name, err)
		}
		if err := out.Close(); err != nil {
			return err
		}
	}
	return nil
}

// writeSilentWAV writes a silent 8 kHz, 8-bit mono WAV file.
func writeSilentWAV(filename string, duration time.Duration) error {
	const sampleRate = 8000
	samples := int(duration.Seconds() * sampleRate)

	header := make([]byte, 44)
	copy(header[0:], "RIFF")
	binary.LittleEndian.PutUint32(header[4:], uint32(36+samples))
	copy(header[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(header[16:], 16)         // fmt chunk size
	binary.LittleEndian.PutUint16(header[20:], 1)          // PCM
	binary.LittleEndian.PutUint16(header[22:], 1)          // mono
	binary.LittleEndian.PutUint32(header[24:], sampleRate) // samples per second
	binary.LittleEndian.PutUint32(header[28:], sampleRate) // bytes per second
	binary.LittleEndian.PutUint16(header[32:], 1)          // bytes per sample
	binary.LittleEndian.PutUint16(header[34:], 8)          // bits per sample
	copy(header[36:], "data")
	binary.LittleEndian.PutUint32(header[40:], uint32(samples))

	// Unsigned 8-bit PCM is silent at 0x80.
	data := append(header, bytes.Repeat([]byte{0x80}, samples)...)
	if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0o644)
}

func compose(args ...string) error {
	cmd := exec.Command("docker", append([]string{"compose"}, args...)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker compose %s: %w", strings.Join(args, " "), err)
	}
	return nil
}

// seed subscribes the admin user to the made-up feeds, unless a previous run
// with -keep already did.
func seed(client *miniflux.Client) (fixture, error) {
	var f fixture

	me, err := client.Me()
	if err != nil {
		return f, err
	}
	// Follow the browser's color scheme, show the newest entries first, and
	// keep entries unread when they are opened, so that every screenshot
	// shows the same unread count.
	theme, direction, markReadOnView := "system_serif", "desc", false
	if _, err := client.UpdateUser(me.ID, &miniflux.UserModificationRequest{
		Theme:          &theme,
		EntryDirection: &direction,
		MarkReadOnView: &markReadOnView,
	}); err != nil {
		return f, err
	}

	feeds, err := client.Feeds()
	if err != nil {
		return f, err
	}
	if len(feeds) == 0 {
		log.Println("Subscribing to feeds")
		categoryIDs := map[string]int64{}
		for _, s := range subscriptions {
			if _, ok := categoryIDs[s.category]; !ok {
				category, err := client.CreateCategory(s.category)
				if err != nil {
					return f, err
				}
				categoryIDs[s.category] = category.ID
			}

			feedID, err := client.CreateFeed(&miniflux.FeedCreationRequest{
				FeedURL:      s.feedURL,
				CategoryID:   categoryIDs[s.category],
				RewriteRules: s.rewriteRules,
			})
			if err != nil {
				return f, fmt.Errorf("subscribing to %s: %w", s.feedURL, err)
			}
			if _, err := client.FeedIcon(feedID); err != nil {
				return f, fmt.Errorf("no icon found for %s: %w", s.feedURL, err)
			}
		}

		if feeds, err = client.Feeds(); err != nil {
			return f, err
		}
	}

	entries, err := client.Entries(&miniflux.Filter{Limit: 100})
	if err != nil {
		return f, err
	}
	for _, entry := range entries.Entries {
		switch entry.Title {
		case articleTitle:
			f.articleID = entry.ID
		case comicTitle:
			f.comicID = entry.ID
		case podcastTitle:
			f.podcastID = entry.ID
		case starredTitle:
			if !entry.Starred {
				if err := client.ToggleStarred(entry.ID); err != nil {
					return f, err
				}
			}
		}
	}

	if f.articleID == 0 || f.comicID == 0 || f.podcastID == 0 {
		return f, fmt.Errorf("missing fixtures: %+v", f)
	}
	return f, nil
}

func capture(baseURL, outputDir string, f fixture, shots []screenshot) error {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("hide-scrollbars", true),
		chromedp.Flag("font-render-hinting", "none"),
	)
	if path := os.Getenv("CHROME_PATH"); path != "" {
		opts = append(opts, chromedp.ExecPath(path))
	}

	// The timeout stops the whole browser if something hangs.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	ctx, cancel = chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()
	ctx, cancel = chromedp.NewContext(ctx)
	defer cancel()

	if err := chromedp.Do(ctx,
		chromedp.Navigate(baseURL+"/"),
		chromedp.SendKeys(chromedp.CSS("#form-username"), adminUsername),
		chromedp.SendKeys(chromedp.CSS("#form-password"), adminPassword),
		chromedp.Submit(chromedp.CSS("#form-password")),
		chromedp.WaitVisible(chromedp.CSS(".items")),
	); err != nil {
		return fmt.Errorf("logging in: %w", err)
	}

	for _, scheme := range []string{"light", "dark"} {
		if err := chromedp.Do(ctx, emulateMedia(scheme)); err != nil {
			return err
		}

		for _, s := range shots {
			name := s.name
			if scheme == "dark" {
				name += "-dark"
			}
			filename := filepath.Join(outputDir, name+".png")
			log.Printf("Capturing %s", filename)

			data, err := take(ctx, baseURL, f, s)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			if err := os.WriteFile(filename, data, 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// emulateMedia makes the page render in the given color scheme, without
// smooth scrolling or transitions.
func emulateMedia(colorScheme string) chromedp.Action[chromedp.Void] {
	return chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		_, err := cdp.Call(ctx, t, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
			Features: []*emulation.MediaFeature{
				{Name: "prefers-color-scheme", Value: colorScheme},
				{Name: "prefers-reduced-motion", Value: "reduce"},
			},
		})
		return err
	})
}

// waitForPage resolves once fonts, visible images and the duration of media
// players have loaded. Lazy-loaded images below the fold never load, so they
// are skipped.
const waitForPage = `Promise.race([
	new Promise(resolve => setTimeout(resolve, 5000)),
	Promise.all([
		document.fonts.ready,
		...Array.from(document.images, img => img.complete || (img.loading === "lazy" && img.getBoundingClientRect().top > innerHeight) ? null : new Promise(resolve => {
			img.addEventListener("load", resolve);
			img.addEventListener("error", resolve);
		})),
		...Array.from(document.querySelectorAll("audio, video"), media => media.readyState >= 1 ? null : new Promise(resolve => {
			media.addEventListener("loadedmetadata", resolve);
			media.addEventListener("error", resolve);
		})),
	]),
]).then(() => true)`

// clipRect returns the vertical extent, in document coordinates, of every
// element matching the given selectors.
const clipRect = `(selectors => {
	let top = Infinity, bottom = -Infinity;
	for (const selector of selectors) {
		for (const element of document.querySelectorAll(selector)) {
			const rect = element.getBoundingClientRect();
			top = Math.min(top, rect.top + window.scrollY);
			bottom = Math.max(bottom, rect.bottom + window.scrollY);
		}
	}
	return top === Infinity ? null : {top, bottom};
})`

type extent struct {
	Top    float64 `json:"top"`
	Bottom float64 `json:"bottom"`
}

func take(ctx context.Context, baseURL string, f fixture, s screenshot) ([]byte, error) {
	viewport := []chromedp.EmulateViewportOption{chromedp.EmulateScale(deviceScaleFactor)}
	if s.mobile {
		viewport = append(viewport, chromedp.EmulateMobile, chromedp.EmulateTouch)
	}
	if err := chromedp.Do(ctx,
		chromedp.EmulateViewport(s.width, s.height, viewport...),
		chromedp.Navigate(baseURL+s.path(f)),
	); err != nil {
		return nil, err
	}
	if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool](waitForPage, chromedp.EvalAwaitPromise)); err != nil {
		return nil, err
	}
	if s.keys != "" {
		if err := chromedp.Do(ctx, chromedp.KeyEvent(s.keys)); err != nil {
			return nil, err
		}
	}

	if len(s.clip) == 0 {
		return chromedp.Run(ctx, chromedp.CaptureScreenshot())
	}

	e, err := chromedp.Run(ctx, chromedp.Evaluate[*extent](fmt.Sprintf("%s(%s)", clipRect, quoteList(s.clip))))
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, fmt.Errorf("no element matches %v", s.clip)
	}

	const margin = 8
	top := max(0, e.Top-margin)
	clip := &page.Viewport{X: 0, Y: top, Width: float64(s.width), Height: e.Bottom + margin - top, Scale: 1}
	return chromedp.Run(ctx, func(ctx context.Context, t *chromedp.Target) ([]byte, error) {
		captureBeyondViewport := true
		r, err := cdp.Call(ctx, t, page.CaptureScreenshot, page.CaptureScreenshotParams{
			Format:                page.CaptureScreenshotFormatPng,
			Clip:                  clip,
			CaptureBeyondViewport: &captureBeyondViewport,
		})
		return r.Data, err
	})
}

// quoteList formats a list of strings as a JavaScript array literal.
func quoteList(values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = fmt.Sprintf("%q", v)
	}
	return "[" + strings.Join(quoted, ",") + "]"
}
