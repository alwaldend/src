package site

import (
	_ "embed"
)

//go:embed site*_archive.tar
var Site []byte
