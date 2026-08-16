package repository

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"

	"advert-query/internal/models"
)

// OpenSearchClient abstracts HTTP interactions with OpenSearch.
type OpenSearchClient struct {
	client *http.Client
	url    string
	index  string
	user   string
	pass   string
}

func NewOpenSearchClient(client *http.Client, url, index, user, pass string) *OpenSearchClient {
	return &OpenSearchClient{
		client: client,
		url:    url,
		index:  index,
		user:   user,
		pass:   pass,
	}
}

func (c *OpenSearchClient) Search(ctx context.Context, body map[string]interface{}) (*models.OsResponse[models.AdvertDto], error) {
	url := fmt.Sprintf("%s/%s/_search", c.url, c.index)
	return doSearch[models.AdvertDto](c, ctx, url, body)
}

func (c *OpenSearchClient) SearchByID(ctx context.Context, id string) (*models.AdvertDtoDetails, error) {
	body := map[string]interface{}{
		"query": map[string]interface{}{
			"term": map[string]interface{}{
				"id": id,
			},
		},
		"_source": map[string]interface{}{
			"excludes": []string{"search_embedding"},
		},
	}

	url := fmt.Sprintf("%s/%s/_search", c.url, c.index)

	reqBody, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	c.setAuth(req)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		buf := new(bytes.Buffer)
		buf.ReadFrom(resp.Body)
		return nil, fmt.Errorf("%s", buf.String())
	}

	var osResponse map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&osResponse); err != nil {
		return nil, err
	}

	hits, ok := osResponse["hits"].(map[string]interface{})["hits"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid OpenSearch response format")
	}

	if len(hits) == 0 {
		return nil, fmt.Errorf("advert with ID %s not found", id)
	}

	hit, ok := hits[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid hit format")
	}

	source, ok := hit["_source"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("missing _source in response")
	}

	sourceBytes, _ := json.Marshal(source)
	var advert models.AdvertDtoDetails
	if err := json.Unmarshal(sourceBytes, &advert); err != nil {
		return nil, fmt.Errorf("failed to deserialize advert: %w", err)
	}

	return &advert, nil
}

func doSearch[T any](c *OpenSearchClient, ctx context.Context, url string, body map[string]interface{}) (*models.OsResponse[T], error) {
	reqBody, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	c.setAuth(req)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		buf := new(bytes.Buffer)
		buf.ReadFrom(resp.Body)
		return nil, fmt.Errorf("%s", buf.String())
	}

	var osResp models.OsResponse[T]
	if err := json.NewDecoder(resp.Body).Decode(&osResp); err != nil {
		return nil, err
	}
	return &osResp, nil
}

func (c *OpenSearchClient) setAuth(req *http.Request) {
	if c.user != "" && c.pass != "" {
		req.SetBasicAuth(c.user, c.pass)
	}
}

// Cursor helpers.
func EncodeCursor(values []interface{}) string {
	b, _ := json.Marshal(values)
	return base64.StdEncoding.EncodeToString(b)
}

func DecodeCursor(s string) ([]interface{}, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	var values []interface{}
	if err := json.Unmarshal(b, &values); err != nil {
		return nil, err
	}
	return values, nil
}
