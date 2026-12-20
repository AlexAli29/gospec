//go:build !go1.27

package codecs

import "net/http"

func additional(*http.ServeMux) {}

const v2Available = false
