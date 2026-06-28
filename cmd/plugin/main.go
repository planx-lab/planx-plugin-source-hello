package main

import (
	"github.com/planx-lab/planx-plugin-source-hello/internal/plugin"
	"github.com/planx-lab/planx-sdk-go/sdk"
)

func main() {
	sdk.ServeSource(plugin.New)
}
