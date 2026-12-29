package darwin_arm64

import _ "embed"

// Library holds the gzip-compressed native library for darwin_arm64.
//
//go:embed lib.gz
var Library []byte
