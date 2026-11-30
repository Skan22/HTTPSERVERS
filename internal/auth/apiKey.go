package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetAPIKey(headers http.Header) (string, error){
	Key, found := strings.CutPrefix(headers.Get("Authorization"), "ApiKey ")
	Key = strings.TrimSpace(Key)
	if !found || Key == "" {
		return "", errors.New("missing or malformed Api Key")
	}
	return Key, nil
}