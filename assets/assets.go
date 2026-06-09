package assets

import (
	_ "embed"
)

//go:embed draft_content_template.json
var DraftContentTemplate []byte

//go:embed draft_meta_info.json
var DraftMetaInfo []byte
