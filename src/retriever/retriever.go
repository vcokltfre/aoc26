package retriever

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/anaskhan96/soup"
	"github.com/vcokltfre/aoc26/src/cache"
)

func recursiveGetText(el soup.Root) string {
	if len(el.Children()) == 0 {
		return el.Text()
	}

	built := ""
	for _, node := range el.Children() {
		built += node.Text()
		built += recursiveGetText(node)
	}
	return built
}

type TokenLocation struct {
	Url   string `json:"url"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

type Retriever struct {
	cache     *cache.Cache
	pages     map[string][]byte
	pageMains map[string]string
}

func (r *Retriever) getPageMain(url string) (string, error) {
	if _, ok := r.pages[url]; !ok {
		if _, err := r.getPage(url); err != nil {
			return "", err
		}
	}

	if pm, ok := r.pageMains[url]; ok {
		return pm, nil
	}

	data := string(r.pages[url])
	s := soup.HTMLParse(data)

	main := s.Find("main")
	if main.Error != nil {
		return "", io.EOF
	}

	tx := recursiveGetText(main)
	r.pageMains[url] = tx
	return tx, nil
}

func (r *Retriever) findUnretrievedPage() (string, error) {
	for u := range r.pages {
		data := string(r.pages[u])
		s := soup.HTMLParse(data)

		elems := s.FindAll("a")
		for _, elem := range elems {
			href := elem.Attrs()["href"]

			if strings.HasPrefix(href, "/") {
				href = "https://adventofcode.com" + href
			}

			if _, ok := r.pages[href]; !ok {
				// Make sure the URL has the correct host
				parsed, err := url.Parse(href)
				if err != nil {
					continue
				}
				if parsed.Host != "adventofcode.com" {
					continue
				}
				return href, nil
			}
		}
	}

	return "", io.EOF
}

func (r *Retriever) getPage(url string) ([]byte, error) {
	pd, ok, err := r.cache.Get(url)
	if err != nil {
		return nil, err
	}
	if ok {
		r.pages[url] = pd
		return pd, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	r.pages[url] = body
	if err := r.cache.Set(url, body); err != nil {
		return nil, err
	}
	return r.pages[url], nil
}

func (r *Retriever) nextPage() error {
	npUrl := "https://adventofcode.com/2026/day/1"

	if len(r.pages) > 0 {
		np, err := r.findUnretrievedPage()
		if err != nil {
			return err
		}
		npUrl = np
	}

	_, err := r.getPage(npUrl)
	if err != nil {
		return err
	}
	return nil
}

func (r *Retriever) GetTokenLocation(tok string) (*TokenLocation, error) {
	for {
		for url := range r.pages {
			m, err := r.getPageMain(url)
			if err != nil {
				if errors.Is(err, io.EOF) {
					continue
				}

				return nil, err
			}

			idx := strings.Index(m, tok)
			if idx == -1 {
				continue
			}

			return &TokenLocation{
				Url:   url,
				Start: idx,
				End:   idx + len(tok),
			}, nil
		}

		if err := r.nextPage(); err != nil {
			return nil, err
		}
	}
}

func (r *Retriever) GetTokenAt(url string, start int, end int) (string, error) {
	m, err := r.getPageMain(url)
	if err != nil {
		return "", err
	}
	if start < 0 || end > len(m) || start > end {
		return "", io.EOF
	}
	return m[start:end], nil
}

func NewRetriever(c *cache.Cache) *Retriever {
	r := &Retriever{
		cache:     c,
		pages:     make(map[string][]byte),
		pageMains: make(map[string]string),
	}

	return r
}
