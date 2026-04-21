package client

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strings"
    //"log"
)

func (c *Client) GetDev(id string) (Dev, error) {
    req, err := http.NewRequest("GET", fmt.Sprintf("%s/dev/id/%s", c.HostURL, id), nil)
    if err != nil {
        return Dev{}, err
    }

    body, err := c.doRequest(req)
    if err != nil {
        return Dev{}, err
    }

    var dev Dev
    err = json.Unmarshal(body, &dev)
    if err != nil {
        return Dev{}, err
    }

    return dev, nil
}

func (c *Client) CreateDev(name string) (*Dev, error) {
    rb, err := json.Marshal(struct {
        Name  string `json:"name"`
    }{
        Name:  name,
    })
    if err != nil {
        return nil, err
    }

    req, err := http.NewRequest("POST", fmt.Sprintf("%s/dev", c.HostURL), strings.NewReader(string(rb)))
    if err != nil {
        return nil, err
    }

    body, err := c.doRequest(req)
    if err != nil {
        return nil, err
    }

    newDev := Dev{}
    err = json.Unmarshal(body, &newDev)
    if err != nil {
        return nil, err
    }

    return &newDev, nil
}
