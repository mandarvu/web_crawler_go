package extract

import (
	"net/url"
	"reflect"
	"testing"
)

type test struct {
	name      string
	inputBody string
	actual    string
	expected  string
}

func TestGetHeadingFromHTMLBasic(t *testing.T) {
	tests := make([]test, 7)

	tests[0] = test{
		name: "Just a heading",
		inputBody: `<html>
									<body>
										<h1>
										this is a heading
										</h1>
									</body>
								</html>`,
		expected: "this is a heading",
	}

	tests[1] = test{
		name: "Heading before paragraph",
		inputBody: `<html>
					<body>
						<h1>
						this is a heading
						</h1>
						<main>
							<p>
								this is a paragraph
							</p>
						</main>
					</body>
				</html>`,
		expected: "this is a heading",
	}

	tests[2] = test{
		name: "Heading between two paragraphs",
		inputBody: `<html>
					<body>
						<p>
							this is a paragraph
						</p>
						<main>
							<h1>
							this is a heading
							</h1>
						</main>
						<p>
							this is another paragraph
						</p>
					</body>
				</html>`,
		expected: "this is a heading",
	}

	tests[3] = test{
		name: "Multiple headinds",
		inputBody: `<html>
					<body>
						<h1>
						this is a heading
						</h1>
						<h2>
						this is another heading
						</h2>
						<main>
							<p>
							this is a paragraph
							</p>
							<p>
							this is another paragraph
							</p>
							</main>
					</body>
				</html>`,
		expected: "this is a heading",
	}

	tests[4] = test{
		name: "No h1, only h2",
		inputBody: `<html>
					<body>
						<h2>
						this is another heading
						</h2>
					</body>
				</html>`,
		expected: "this is another heading",
	}

	tests[5] = test{
		name: "No heading",
		inputBody: `<html>
					<body>
					<main>
						<p>
						this is a paragraph
						</p>
					</main>
					</body>
				</html>`,
		expected: "",
	}

	tests[6] = test{
		name:      "Empty body",
		inputBody: "",
		expected:  "",
	}

	for i, tc := range tests {
		tc.actual = getHeadingFromHTML(tc.inputBody)
		if tc.actual != tc.expected {
			t.Errorf("Test case %d failed: expected %q, got %q", i, tc.expected, tc.actual)
		}
	}
}

func TestGetFirstParagraphFromHTMLMainPriority(t *testing.T) {
	tests := make([]test, 6)
	tests[0] = test{
		name: "Main priority",
		inputBody: `<html><body>
		<p>Outside paragraph.</p>
		<main>
			<p>Main paragraph.</p>
		</main>
	</body></html>`,
		expected: "Main paragraph.",
	}

	tests[1] = test{
		name: "Heading and one paragraph",
		inputBody: `<html><body><h1>Heading is available</h1>
		<main><p>Outside paragraph.</p></main>
	</body></html>`,
		expected: "Outside paragraph.",
	}

	tests[2] = test{
		name: "No heading one paragraph",
		inputBody: `<html><body>
		<main>
		<p>Outside paragraph.</p></main>
	</body></html>`,
		expected: "Outside paragraph.",
	}

	tests[3] = test{
		name: "Two paragrapsh",
		inputBody: `<html><body><main>
		<p>Outside paragraph.</p>
		<p>Second paragraph</p>
		</main>
	</body></html>`,
		expected: "Outside paragraph.",
	}

	tests[4] = test{
		name:      "No paragraph",
		inputBody: `<html><body><main></main></body></html>`,
		expected:  "",
	}

	tests[5] = test{
		name:      "Empty body",
		inputBody: "",
		expected:  "",
	}

	for i, tc := range tests {
		tc.actual = getFirstParagraphFromHTML(tc.inputBody)
		if tc.actual != tc.expected {
			t.Errorf("Test case %d failed: expected %q, got %q", i, tc.expected, tc.actual)
		}
	}
}

func TestGetURLsFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		baseURL  string
		expected []string
		hasError bool
	}{
		{
			name:     "Basic links",
			html:     `<html><body><a href="/about">About</a><a href="https://example.com/contact">Contact</a></body></html>`,
			baseURL:  "https://example.com",
			expected: []string{"https://example.com/about", "https://example.com/contact"},
			hasError: false,
		},
		{
			name:     "No links",
			html:     `<html><body><p>No links here</p></body></html>`,
			baseURL:  "https://example.com",
			expected: []string{},
			hasError: false,
		},
		{
			name:     "Empty HTML",
			html:     "",
			baseURL:  "https://example.com",
			expected: []string{},
			hasError: false,
		},
		{
			name:     "Invalid base URL",
			html:     `<html><body><a href="/about">About</a></body></html>`,
			baseURL:  "invalid-url",
			expected: []string{},
			hasError: true,
		},
		{
			name:     "Anchor only",
			html:     `<html><body><a>Just an anchor</a></body></html>`,
			baseURL:  "https://example.com",
			expected: []string{},
			hasError: false,
		},
		{
			name:     "Mixed valid and invalid links",
			html:     `<html><body><a href="/valid">Valid</a><a href="invalid">Invalid</a><a href="https://valid.com">Valid2</a></body></html>`,
			baseURL:  "https://example.com",
			expected: []string{"https://example.com/valid", "https://valid.com"},
			hasError: false,
		},
		{
			name:     "Links with fragments",
			html:     `<html><body><a href="/page#section">Section</a></body></html>`,
			baseURL:  "https://example.com",
			expected: []string{"https://example.com/page#section"},
			hasError: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseURL, err := url.Parse(tc.baseURL)
			if err != nil {
				if !tc.hasError {
					t.Errorf("Unexpected error parsing base URL: %v", err)
				}
				return
			}

			actual, err := getURLsFromHTML(tc.html, baseURL)

			if tc.hasError {
				if err == nil {
					t.Errorf("Expected an error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if !equalUnordered(actual, tc.expected) {
				t.Errorf("Expected %v, got %v", tc.expected, actual)
			}
		})
	}
}

// Helper function to compare slices without order dependency
func equalUnordered(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	mapA := make(map[string]int)
	for _, s := range a {
		mapA[s]++
	}
	for _, s := range b {
		if mapA[s] == 0 {
			return false
		}
		mapA[s]--
	}
	return true
}

func TestGetImagesFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		baseURL  string
		expected []string
		hasError bool
	}{
		{
			name:     "Basic images",
			html:     `<html><body><img src="/image.jpg"></body></html>`,
			baseURL:  "https://example.com",
			expected: []string{"https://example.com/image.jpg"},
			hasError: false,
		},
		{
			name:     "No images",
			html:     `<html><body><p>No images here</p></body></html>`,
			baseURL:  "https://example.com",
			expected: []string{},
			hasError: false,
		},
		{
			name:     "Anchor only",
			html:     `<html><body><a>Just an anchor</a></body></html>`,
			baseURL:  "https://example.com",
			expected: []string{},
			hasError: false,
		},
		{
			name:     "Mixed valid and invalid images",
			html:     `<html><body><img src="/valid">Valid</img><img src="invalid">Invalid</img></body></html>`,
			baseURL:  "https://example.com",
			expected: []string{"https://example.com/valid"},
			hasError: false,
		},
		{
			name:     "Images with fragments",
			html:     `<html><body><img src="/page#section">Section</img></body></html>`,
			baseURL:  "https://example.com",
			expected: []string{"https://example.com/page#section"},
			hasError: false,
		},
		{
			name:     "Missing src attribute",
			html:     `<html><body><img>No src attribute</img><img src="">Empty src attribute</img></body></html>`,
			baseURL:  "https://example.com",
			expected: []string{},
			hasError: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseURL, err := url.Parse(tc.baseURL)
			if err != nil {
				if !tc.hasError {
					t.Errorf("Unexpected error parsing base URL: %v", err)
				}
				return
			}

			actual, err := getImagesFromHTML(tc.html, baseURL)

			if tc.hasError {
				if err == nil {
					t.Errorf("Expected an error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if !equalUnordered(actual, tc.expected) {
				t.Errorf("Expected %v, got %v", tc.expected, actual)
			}
		})
	}
}

func TestExtractPageData(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <a href="/link1">Link 1</a>
        <img src="/image1.jpg" alt="Image 1">
    </body></html>`

	actual := ExtractPageData(inputBody, inputURL)

	expected := PageData{
		URL:            "https://crawler-test.com",
		Heading:        "Test Title",
		FirstParagraph: "This is the first paragraph.",
		OutgoingLinks:  []string{"https://crawler-test.com/link1"},
		ImageURLs:      []string{"https://crawler-test.com/image1.jpg"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

