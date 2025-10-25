package shelly

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"time"
)

var client = &http.Client{Timeout: time.Duration(10) * time.Second}

type ScriptCreateReq struct {
	Name string `json:"name"`
}

type VirtualComponentCreateReq struct {
	Type   string                 `json:"type"`
	Config VirtualComponentConfig `json:"config"`
}

type VirtualComponentConfig struct {
	Name string                     `json:"name"`
	Meta VirtualComponentConfigMeta `json:"meta"`
}

type VirtualComponentConfigMeta struct {
	UI VirtualComponentConfigMetaUI `json:"ui"`
}

type VirtualComponentConfigMetaUI struct {
	View string `json:"view"`
}

type OnlyId struct {
	Id int `json:"id"`
}

type OnlyKey struct {
	Key string `json:"key"`
}

type ScriptPutCodeReq struct {
	Id     int    `json:"id"`
	Code   string `json:"code"`
	Append bool   `json:"append"`
}

type ScriptSetConfigReq struct {
	Id     int          `json:"id"`
	Config ScriptConfig `json:"config"`
}

type ScriptConfig struct {
	Enable *bool `json:"enable,omitempty"`
}

type ComponentsResponse struct {
	Components []Component `json:"components"`
	Total      int         `json:"total"`
}

type Component struct {
	Key    string          `json:"key"`
	Config ComponentConfig `json:"config"`
	Status ComponentStatus `json:"status"`
}

type ComponentConfig struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	Meta *struct {
		UI struct {
			View string `json:"view"`
		} `json:"ui"`
	} `json:"meta,omitempty"`
}

type ComponentStatus struct {
	Running *bool `json:"running,omitempty"`
}

func getRpc[ResponseBody interface{}](host string, method string) (*ResponseBody, error) {
	url := fmt.Sprintf("http://%s/rpc/%s", host, method)

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to GET components: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("bad response status %s: %s", resp.Status, body)
	}

	result := new(ResponseBody)
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return result, nil
}

func postRpc[RequestBody interface{}, ResponseBody interface{}](host string, method string, body RequestBody) (*ResponseBody, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON body: %v", err)
	}

	url := fmt.Sprintf("http://%s/rpc/%s", host, method)
	resp, err := client.Post(url, "text/plain; charset=utf-8", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to POST script: %v", err)
	}
	defer resp.Body.Close()
	log.Printf("POST %s -> %s", url, resp.Status)
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("   -> %s", body)
	}

	result := new(ResponseBody)
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return result, nil
}

func scriptCreate(host string, name string) (int, error) {
	response, err := postRpc[ScriptCreateReq, OnlyId](
		host,
		"Script.Create",
		ScriptCreateReq{Name: name},
	)
	if err != nil {
		return -1, err
	}
	return response.Id, nil
}

func scriptEnabled(host string, id int, enabled bool) error {
	_, err := postRpc[ScriptSetConfigReq, any](
		host,
		"Script.SetConfig",
		ScriptSetConfigReq{
			Id: id,
			Config: ScriptConfig{
				Enable: &enabled,
			},
		},
	)

	return err
}

func scriptSetRunning(host string, id int, running bool) error {
	method := "Script.Stop"
	if running {
		method = "Script.Start"
	}
	_, err := postRpc[OnlyId, any](
		host,
		method,
		OnlyId{Id: id},
	)
	return err
}

func scriptPutCode(host string, id int, script *bytes.Buffer) error {
	_, err := postRpc[ScriptPutCodeReq, any](
		host,
		"Script.PutCode",
		ScriptPutCodeReq{
			Id:     id,
			Code:   fmt.Sprintf("/**\n * Managed by shelly-script-manager\n */\n\n%s", script),
			Append: false,
		},
	)
	return err
}

func virtualComponentCreate(host string, name string, componentType string, view string) (string, error) {
	resp, err := postRpc[VirtualComponentCreateReq, OnlyId](
		host,
		"Virtual.Add",
		VirtualComponentCreateReq{
			Type: componentType,
			Config: VirtualComponentConfig{
				Name: name,
				Meta: VirtualComponentConfigMeta{
					UI: VirtualComponentConfigMetaUI{
						View: view,
					},
				},
			},
		},
	)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s:%d", componentType, resp.Id), nil
}

func virtualComponentDelete(host string, key string) error {
	_, err := postRpc[OnlyKey, any](
		host,
		"Virtual.Delete",
		OnlyKey{Key: key},
	)
	return err
}

func getComponents(host string, offset int) (*ComponentsResponse, error) {
	return getRpc[ComponentsResponse](host, fmt.Sprintf("Shelly.GetComponents?offset=%d", offset))
}

func getAllComponents(host string, deleteFunc func(Component) bool) ([]Component, error) {
	var allComponents []Component
	offset := 0

	for {
		resp, err := getComponents(host, offset)
		if err != nil {
			return allComponents, err
		}
		offset += len(resp.Components)
		filtered := slices.DeleteFunc(resp.Components, deleteFunc)

		allComponents = append(allComponents, filtered...)
		if offset >= resp.Total {
			return allComponents, nil
		}
	}
}
