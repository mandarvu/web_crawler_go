package extract

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type PageData struct {
	URL            string   `json:"url"`
	Heading        string   `json:"heading"`
	FirstParagraph string   `json:"first_paragraph"`
	OutgoingLinks  []string `json:"outgoing_links"`
	ImageURLs      []string `json:"image_urls"`
}

func getHeadingFromHTML(html string) string {
	html = strings.ReplaceAll(html, "\t", "")
	html = strings.ReplaceAll(html, "\n", "")

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		fmt.Println("Error occured")
	}

	header := doc.Find("h1").Text()

	if header == "" {
		header = doc.Find("h2").Text()
	}

	return header
}

func getFirstParagraphFromHTML(html string) string {
	html = strings.ReplaceAll(html, "\t", "")
	html = strings.ReplaceAll(html, "\n", "")

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		fmt.Println("Error occured")
	}

	firstParagraph := doc.Find("main p").First().Text()

	if firstParagraph == "" {
		firstParagraph = doc.Find("p").First().Text()
	}

	return firstParagraph
}

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	baseURL, err := url.ParseRequestURI(baseURL.String())
	if err != nil {
		return []string{}, err
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return []string{}, err
	}

	links := []string{}

	doc.Find("a").Each(func(_ int, s *goquery.Selection) {
		href, exists := s.Attr("href")

		if !exists {
			return
		}

		if !strings.Contains(href, "http") && !strings.HasPrefix(href, "/") {
			return
		}

		p, err := url.Parse(href)
		if err != nil {
			return
		}

		rel, err := baseURL.Parse(p.String())
		if err != nil {
			return
		}

		links = append(links, rel.String())
	})

	return links, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	baseURL, err := url.ParseRequestURI(baseURL.String())
	if err != nil {
		return []string{}, err
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return []string{}, err
	}

	images := []string{}

	doc.Find("img").Each(func(_ int, s *goquery.Selection) {
		href, exists := s.Attr("src")

		if !exists {
			return
		}

		if !strings.Contains(href, "http") && !strings.HasPrefix(href, "/") {
			return
		}

		p, err := url.Parse(href)
		if err != nil {
			return
		}

		rel, err := baseURL.Parse(p.String())
		if err != nil {
			return
		}

		images = append(images, rel.String())
	})

	return images, nil
}

func ExtractPageData(html, pageURL string) PageData {
	u, err := url.Parse(pageURL)
	if err != nil {
		return PageData{}
	}

	outLinks, err := getURLsFromHTML(html, u)
	if err != nil {
		fmt.Println("Couldn't get URLs from HTML")
		return PageData{}
	}

	imageURLS, err := getImagesFromHTML(html, u)
	if err != nil {
		fmt.Println("Couldn't get Image links")
		return PageData{}
	}

	extractedData := PageData{
		URL:            pageURL,
		Heading:        getHeadingFromHTML(html),
		FirstParagraph: getFirstParagraphFromHTML(html),
		OutgoingLinks:  outLinks,
		ImageURLs:      imageURLS,
	}

	return extractedData
}

func GetHTML(rawURL string) (string, error) {
	header := http.Header{}
	header.Add("user-agent", "BootCrawler/1.0")

	client := http.Client{}

	body := strings.NewReader("")

	request, err := http.NewRequest(http.MethodGet, rawURL, body)
	if err != nil {
		return "", fmt.Errorf("request could not be made: %v", err)
	}

	request.Header = header

	resp, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("no response: %v", err)
	}

	websiteText, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("could not read body: %v", err)
	}

	return string(websiteText), nil
}
