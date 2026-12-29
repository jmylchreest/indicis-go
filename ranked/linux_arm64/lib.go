package linux_arm64

import _ "embed"

// Library holds the gzip-compressed native library for linux_arm64.
//
//go:embed lib.gz
var Library []byte
