package extractor

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// ── URL resolution ────────────────────────────────────────────────────────────

var (
	amazonASINRegex   = regexp.MustCompile(`/(?:dp|gp/product|gp/aw/d)/([A-Z0-9]{10})|\bpd_rd_i=([A-Z0-9]{10})\b`)
	ebayItemIDRegex   = regexp.MustCompile(`/itm/(?:[^/]+/)?(\d+)`)
	ebayIIDQueryRegex = regexp.MustCompile(`[?&]iid=(\d+)`)
)

// resolveAmazonURL normalises Amazon tracking/short links to a plain product URL.
// amzn.to → follows redirect; /x/c/ affiliate links → embedded URL; /sspa/click → url param.
// All other URLs are returned unchanged.
func resolveAmazonURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL, err
	}
	host := strings.ToLower(u.Host)

	switch {
	case host == "amzn.to":
		return resolveViaLocationHeader(rawURL)

	case isAmazonHost(host) && strings.HasPrefix(u.Path, "/x/c/"):
		if idx := strings.Index(rawURL, "https://www.amazon."); idx != -1 {
			resolved := rawURL[idx:]
			log.Printf("extractor: resolved affiliate link %s -> %s", rawURL, resolved)
			return resolved, nil
		}

	case isAmazonHost(host) && strings.HasPrefix(u.Path, "/sspa/click"):
		if urlParam := u.Query().Get("url"); urlParam != "" {
			resolved := "https://" + host + urlParam
			log.Printf("extractor: resolved sspa/click link %s -> %s", rawURL, resolved)
			return resolved, nil
		}
	}

	return rawURL, nil
}

func isAmazonHost(host string) bool {
	return strings.Contains(host, ".amazon.")
}

func resolveViaLocationHeader(rawURL string) (string, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Head(rawURL)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	location := resp.Header.Get("Location")
	if location == "" {
		return "", fmt.Errorf("URL %s returned no Location header", rawURL)
	}
	log.Printf("extractor: resolved short link %s -> %s", rawURL, location)
	return location, nil
}

// detectSourceType identifies the marketplace from the URL host.
func detectSourceType(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "unknown"
	}
	host := strings.ToLower(u.Host)
	switch {
	case strings.Contains(host, "amazon."):
		return "amazon"
	case strings.Contains(host, "aliexpress."):
		return "aliexpress"
	case strings.Contains(host, "ebay."):
		return "ebay"
	default:
		return "unknown"
	}
}

// extractDomain returns the host portion of the URL.
func extractDomain(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return u.Host
}

// extractSourceID pulls the marketplace-specific product identifier from the URL.
func extractSourceID(rawURL, sourceType string) (string, bool) {
	if rawURL == "" {
		return "", false
	}
	switch sourceType {
	case "amazon":
		return amazonASINFromURL(rawURL)
	case "aliexpress":
		return aliExpressIDFromURL(rawURL)
	case "ebay":
		return ebayItemIDFromURL(rawURL)
	default:
		return "", false
	}
}

func amazonASINFromURL(rawURL string) (string, bool) {
	matches := amazonASINRegex.FindStringSubmatch(rawURL)
	if len(matches) == 0 {
		return "", false
	}
	if matches[1] != "" {
		return matches[1], true
	}
	if matches[2] != "" {
		return matches[2], true
	}
	return "", false
}

func aliExpressIDFromURL(rawURL string) (string, bool) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", false
	}
	for _, part := range strings.Split(u.Path, "/") {
		if strings.HasSuffix(part, ".html") {
			return strings.TrimSuffix(part, ".html"), true
		}
	}
	return "", false
}

func ebayItemIDFromURL(rawURL string) (string, bool) {
	if m := ebayIIDQueryRegex.FindStringSubmatch(rawURL); len(m) >= 2 {
		return m[1], true
	}
	m := ebayItemIDRegex.FindStringSubmatch(rawURL)
	if len(m) < 2 {
		return "", false
	}
	return m[1], true
}

// detectAliExpressCountry returns the ISO-3166-1 alpha-2 country code from an AliExpress domain.
// Falls back to "US".
func detectAliExpressCountry(domain string) string {
	domain = strings.ToLower(domain)
	if idx := strings.LastIndex(domain, ":"); idx != -1 {
		domain = domain[:idx]
	}
	ccTLD := map[string]string{
		"aliexpress.ru": "RU",
		"aliexpress.br": "BR",
	}
	if cc, ok := ccTLD[domain]; ok {
		return cc
	}
	subdomain := map[string]string{
		"es": "ES", "fr": "FR", "de": "DE", "it": "IT", "nl": "NL",
		"pl": "PL", "pt": "PT", "tr": "TR", "ar": "SA", "ko": "KR",
		"ja": "JP", "he": "IL",
	}
	if strings.HasSuffix(domain, ".aliexpress.com") {
		sub := strings.TrimSuffix(domain, ".aliexpress.com")
		if cc, ok := subdomain[sub]; ok {
			return cc
		}
	}
	return "US"
}

// ── Source API client ─────────────────────────────────────────────────────────

var supportedAmazonDomains = map[string]bool{
	"amazon.com": true,
	"amazon.mx":  true,
	"amazon.ca":  true,
}

type sourceClient struct {
	baseURL    string
	httpClient *http.Client
}

func newSourceClient(baseURL string) *sourceClient {
	return &sourceClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func fetchJSON[T any](client *http.Client, rawURL string) (T, error) {
	var zero T
	resp, err := client.Get(rawURL)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return zero, fmt.Errorf("source API returned status %d for %s", resp.StatusCode, rawURL)
	}

	var result T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return zero, fmt.Errorf("decode response from %s: %w", rawURL, err)
	}
	return result, nil
}

func (s *sourceClient) getAmazonDetail(productID, domain string) (*amazonProduct, error) {
	endpoint := s.baseURL + "/api/products/detail/amazon/" + productID // + "?refresh=true"
	if supportedAmazonDomains[domain] {
		endpoint += "&domain=" + domain
	}
	resp, err := fetchJSON[amazonResponse](s.httpClient, endpoint)
	if err != nil {
		return nil, err
	}
	if resp.Data.Product.SourceProductID == nil {
		return nil, fmt.Errorf("amazon product not found: %s", productID)
	}
	return &resp.Data.Product, nil
}

func (s *sourceClient) getAliExpressDetail(productID, shipTo string) (*aliProduct, error) {
	if shipTo == "" {
		shipTo = "US"
	}
	endpoint := s.baseURL + "/api/products/detail/aliexpress/" + productID + "?ship_to=" + shipTo // + "?refresh=true"
	resp, err := fetchJSON[aliExpressResponse](s.httpClient, endpoint)
	if err != nil {
		return nil, err
	}
	if resp.Data.Product.SourceProductID == nil {
		return nil, fmt.Errorf("aliexpress product not found: %s", productID)
	}
	return &resp.Data.Product, nil
}

func (s *sourceClient) getEbayDetail(productID string) (*ebayProduct, error) {
	endpoint := s.baseURL + "/api/products/detail/ebay/" + productID // + "?refresh=true"
	resp, err := fetchJSON[ebayResponse](s.httpClient, endpoint)
	if err != nil {
		return nil, err
	}
	if resp.Data.Product.SourceProductID == nil {
		return nil, fmt.Errorf("ebay product not found: %s", productID)
	}
	return &resp.Data.Product, nil
}
