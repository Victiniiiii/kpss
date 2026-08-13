package supabase

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Client, Supabase REST (PostgREST) erişimi için minimal istemcidir.
// Admin aracı service_role ile yazar; istemci tarafı RLS'e tabidir.
type Client struct {
	baseURL string
	apiKey  string // service_role veya anon
	http    *http.Client
}

func New(baseURL, apiKey string) *Client {
	return &Client{baseURL: baseURL, apiKey: apiKey, http: &http.Client{}}
}

func (c *Client) do(req *http.Request, out any) error {
	if req.Header.Get("apikey") == "" {
		req.Header.Set("apikey", c.apiKey)
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		raw, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("supabase %s: %d %s", req.URL.Path, resp.StatusCode, string(raw))
	}

	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

// Insert, tek kayıt ekler; dönen satır out'a yazılır (return=representation).
func (c *Client) Insert(table string, row any, out any) error {
	b, err := json.Marshal(row)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("POST", c.baseURL+"/rest/v1/"+table+"?select=*", bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Prefer", "return=representation")
	return c.do(req, out)
}

// Select, filtreli sorgu yapar. q: URL query string (ör. "published=eq.true")
func (c *Client) Select(table, q string, out any) error {
	req, err := http.NewRequest("GET", c.baseURL+"/rest/v1/"+table+"?"+q, nil)
	if err != nil {
		return err
	}
	return c.do(req, out)
}

// Delete, filtreye uyan satırları siler. filter: URL query (ör. "id=eq.<uuid>").
func (c *Client) Delete(table, filter string) error {
	req, err := http.NewRequest("DELETE", c.baseURL+"/rest/v1/"+table+"?"+filter, nil)
	if err != nil {
		return err
	}
	return c.do(req, nil)
}
