package main

import (
	"github.com/planx-lab/planx-plugin-source-hello/internal/plugin"
	"github.com/planx-lab/planx-sdk-go/sdk"
)

func main() {
	sdk.Serve(sdk.Plugin{
		ID:          "source-hello",
		Version:     "1.0.0",
		DisplayName: "Hello Source",
		Description: "Acceptance Test Source Plugin",
		Summary:     "Emits a configurable message a configurable number of times, then EOF.",
		Components: []sdk.ComponentSpec{{
			ID:          "source",
			Kind:        sdk.KindSource,
			DisplayName: "Hello Source",
			Source:      plugin.New,
			ConfigSchema: sdk.Schema(
				sdk.StringField("message", sdk.WithDefault(sdk.StringValue("Hello Planx 4.0"))),
				sdk.IntegerField("count", sdk.WithDefault(sdk.IntValue(3))),
			),
		}},
	})
}
