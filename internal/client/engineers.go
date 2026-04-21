package client

import (
	"encoding/json"
	"fmt"
	"net/http"
    "strings"
    "log"
)

func (c *Client) GetEngineers() ([]Engineer, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/engineers", c.HostURL), nil)
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	engineers := []Engineer{}
	err = json.Unmarshal(body, &engineers)
	if err != nil {
		return nil, err
	}

	return engineers, nil
}

func (c *Client) GetEngineer(id string) (Engineer, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/engineers/id/%s", c.HostURL, id), nil)
	if err != nil {
		return Engineer{}, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return Engineer{}, err
	}

	var engineer Engineer
	err = json.Unmarshal(body, &engineer)
	if err != nil {
		return Engineer{}, err
	}

	return engineer, nil
}

func (c *Client) CreateEngineer(name string, email string) (*Engineer, error) {
	rb, err := json.Marshal(struct {
        Name  string `json:"name"`
        Email string `json:"email"`
    }{
        Name:  name,
        Email: email,
    })
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", fmt.Sprintf("%s/engineers", c.HostURL), strings.NewReader(string(rb)))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	newEngineer := Engineer{}
	err = json.Unmarshal(body, &newEngineer)
	if err != nil {
		return nil, err
	}

	return &newEngineer, nil
}

func (c *Client) UpdateEngineer(name string, email string, id string) (*Engineer, error) {
    // Debugging
    log.Printf("[DEBUG] UpdateEngineer URL: %s/engineers/%s", c.HostURL, id)

	rb, err := json.Marshal(struct {
        Name  string `json:"name"`
        Email string `json:"email"`
    }{
        Name:  name,
        Email: email,
    })
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("PUT", fmt.Sprintf("%s/engineers/%s", c.HostURL, id), strings.NewReader(string(rb)))
	if err != nil {
		return nil, err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return nil, err
	}

	engineer := Engineer{}
	err = json.Unmarshal(body, &engineer)
	if err != nil {
		return nil, err
	}

	return &engineer, nil
}

func (c *Client) DeleteEngineer(engineerID string) error {
	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/engineers/%s", c.HostURL, engineerID), nil)
	if err != nil {
		return err
	}

	body, err := c.doRequest(req)
	if err != nil {
		return err
	}

	log.Printf("[DEBUG] DeleteEngineer response body: %s", string(body))

	/*if string(body) != "Deleted engineer" {
		return errors.New(string(body))
	}*/

	return nil
}
