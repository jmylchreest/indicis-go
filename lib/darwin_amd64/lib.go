package darwin_amd64

import _ "embed"

// Library holds the gzip-compressed native library for darwin_amd64.
//
//go:embed lib.gz
var Library []byte
