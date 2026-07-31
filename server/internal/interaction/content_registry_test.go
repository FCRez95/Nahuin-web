package interaction

import (
	"nahuin/server/internal/content"
	"nahuin/server/internal/testcontent"
)

func testRegistry() (*content.Registry, error) {
	return testcontent.LoadRegistry()
}
