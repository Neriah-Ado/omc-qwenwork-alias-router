package main

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
)

const resourcePrefix = "/v0/resource/plugins/omc-qwenwork-alias-router/"

//go:embed assets/omc.json
var descriptor []byte

//go:embed assets/logo.png
var logo []byte

func handleManagement(raw []byte) (pluginapi.ManagementResponse, error) {
	var req pluginapi.ManagementRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return pluginapi.ManagementResponse{}, err
	}
	if req.Method != "GET" {
		return pluginapi.ManagementResponse{
			StatusCode: http.StatusMethodNotAllowed,
			Headers:    http.Header{"Allow": []string{"GET"}},
		}, nil
	}
	var body []byte
	var contentType string
	switch req.Path {
	case resourcePrefix + "logo.png":
		body, contentType = logo, "image/png"
	case resourcePrefix + "omc.json":
		body, contentType = descriptor, "application/json; charset=utf-8"
	default:
		if strings.HasPrefix(req.Path, resourcePrefix) {
			return pluginapi.ManagementResponse{StatusCode: http.StatusNotFound}, nil
		}
		return pluginapi.ManagementResponse{StatusCode: http.StatusNotFound}, nil
	}
	return pluginapi.ManagementResponse{
		StatusCode: http.StatusOK,
		Headers:    http.Header{"Content-Type": []string{contentType}},
		Body:       body,
	}, nil
}
