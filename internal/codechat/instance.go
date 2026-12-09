package codechat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type CreateInstanceParams struct {
	InstanceName string `json:"instanceName"`
	Description  string `json:"description"`
}

type CreateInstanceResponse struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Auth        struct {
		ID    int    `json:"id"`
		Token string `json:"token"`
	} `json:"Auth"`
}

type FetchInstanceResponse struct {
	ID                 int                `json:"id"`
	Name               string             `json:"name"`
	Description        string             `json:"description"`
	ConnectionStatus   string             `json:"connectionStatus"`
	OwnerJid           string             `json:"ownerJid"`
	ProfilePicURL      string             `json:"profilePicUrl"`
	CreatedAt          time.Time          `json:"createdAt"`
	UpdatedAt          time.Time          `json:"updatedAt"`
	ExternalAttributes string             `json:"externalAttributes"`
	Auth               InstanceAuth       `json:"Auth,omitempty"`
	Webhook            SetWebhookResponse `json:"Webhook,omitempty"`
}

type InstanceAuth struct {
	ID    int    `json:"id"`
	Token string `json:"token"`
}

type ConnectInstanceResponse struct {
	Count  int    `json:"count"`
	Base64 string `json:"base64"`
}

func (c *Client) CreateInstance(ctx context.Context, payload CreateInstanceParams) (*CreateInstanceResponse, error) {
	p := "/instance/create"
	req, err := c.newRequest(ctx, http.MethodPost, p, payload)
	if err != nil {
		return nil, err
	}
	jr, _, err := c.do(req)
	if err != nil {
		return nil, err
	}
	var resp CreateInstanceResponse
	if err := json.Unmarshal(jr, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) FetchInstance(ctx context.Context) (*FetchInstanceResponse, error) {
	if c.instance == "" {
		return nil, fmt.Errorf("instance is required")
	}
	p := "/instance/fetchInstance/" + url.PathEscape(c.instance)
	req, err := c.newRequest(ctx, http.MethodGet, p, nil)
	if err != nil {
		return nil, err
	}
	jr, _, err := c.do(req)
	if err != nil {
		var apiError *APIError
		if errors.As(err, &apiError) && apiError.StatusCode == http.StatusBadRequest {
			var body struct {
				Message  json.RawMessage `json:"message"`
				Response struct {
					Message json.RawMessage `json:"message"`
				} `json:"response"`
			}
			if json.Unmarshal([]byte(apiError.Body), &body) == nil {
				if len(body.Message) == 0 {
					body.Message = body.Response.Message
				}
				var messages []string
				var message string
				if json.Unmarshal(body.Message, &message) == nil {
					messages = []string{message}
				} else {
					_ = json.Unmarshal(body.Message, &messages)
				}
				if len(messages) == 1 {
					message = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(messages[0])), "the ")
					quotedInstanceMessage := fmt.Sprintf("The %q instance does not exist or is not connected", c.instance)
					if message == "instance does not exist or is not connected" || strings.TrimSpace(messages[0]) == quotedInstanceMessage {
						return &FetchInstanceResponse{Name: c.instance, ConnectionStatus: "NOT_CONNECTED"}, nil
					}
				}
			}
		}
		return nil, err
	}
	var resp FetchInstanceResponse
	if err := json.Unmarshal(jr, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) FetchInstances(ctx context.Context) ([]FetchInstanceResponse, error) {
	p := "/instance/fetchInstances"
	req, err := c.newRequest(ctx, http.MethodGet, p, nil)
	if err != nil {
		return nil, err
	}
	jr, _, err := c.do(req)
	if err != nil {
		return nil, err
	}
	var resp []FetchInstanceResponse
	if err := json.Unmarshal(jr, &resp); err == nil {
		return resp, nil
	}
	var wrapped struct {
		Instances []FetchInstanceResponse `json:"instances"`
		Data      []FetchInstanceResponse `json:"data"`
	}
	if err := json.Unmarshal(jr, &wrapped); err != nil {
		return nil, err
	}
	if wrapped.Instances != nil {
		return wrapped.Instances, nil
	}
	return wrapped.Data, nil
}

func (c *Client) ConnectInstance(ctx context.Context) (*ConnectInstanceResponse, error) {
	if c.instance == "" {
		return nil, fmt.Errorf("instance is required")
	}
	p := "/instance/connect/" + url.PathEscape(c.instance)
	req, err := c.newRequest(ctx, http.MethodGet, p, nil)
	if err != nil {
		return nil, err
	}
	jr, _, err := c.do(req)
	if err != nil {
		return nil, err
	}
	var resp ConnectInstanceResponse
	if err := json.Unmarshal(jr, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) LogoutInstance(ctx context.Context) (*json.RawMessage, error) {
	if c.instance == "" {
		return nil, fmt.Errorf("instance is required")
	}
	p := "/instance/logout/" + url.PathEscape(c.instance)
	req, err := c.newRequest(ctx, http.MethodDelete, p, nil)
	if err != nil {
		return nil, err
	}
	jr, _, err := c.do(req)
	if err != nil {
		return nil, err
	}
	return &jr, nil
}

func (c *Client) DeleteInstance(ctx context.Context) (*json.RawMessage, error) {
	if c.instance == "" {
		return nil, fmt.Errorf("instance is required")
	}
	p := "/instance/delete/" + url.PathEscape(c.instance)
	req, err := c.newRequest(ctx, http.MethodDelete, p, nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Set("force", "true")
	req.URL.RawQuery = q.Encode()
	jr, _, err := c.do(req)
	if err != nil {
		return nil, err
	}
	return &jr, nil
}

func (c *Client) DeleteInstanceByName(ctx context.Context, instance string) (*json.RawMessage, error) {
	if instance == "" {
		return nil, fmt.Errorf("instance is required")
	}
	instances, err := c.FetchInstances(ctx)
	if err != nil {
		return nil, err
	}
	instanceToken := ""
	found := false
	for _, i := range instances {
		if i.Name == instance {
			found = true
			instanceToken = i.Auth.Token
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("instance not found")
	}

	p := "/instance/delete/" + url.PathEscape(instance)
	req, err := c.newRequest(ctx, http.MethodDelete, p, nil)
	if err != nil {
		return nil, err
	}
	if instanceToken != "" {
		req.Header.Set("Authorization", "Bearer "+instanceToken)
	}

	q := req.URL.Query()
	q.Set("force", "true")
	req.URL.RawQuery = q.Encode()

	jr, _, err := c.do(req)
	if err != nil {
		return nil, err
	}
	return &jr, nil
}
