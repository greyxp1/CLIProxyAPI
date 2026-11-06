package handlers

import (
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
)

const ModelProviderContextKey = "cliproxy.model_provider"

// WebsocketTapContextKey holds a func(event string, payload []byte) that observes each Responses websocket
// request and response payload.
const WebsocketTapContextKey = "cliproxy.websocket_tap"

// FilterModelsByProvider keeps the models served by the provider the request asked for, if any.
func FilterModelsByProvider(c *gin.Context, models []map[string]any) []map[string]any {
	provider := c.GetString(ModelProviderContextKey)
	if provider == "" {
		return models
	}
	modelRegistry := registry.GetGlobalRegistry()
	return slices.DeleteFunc(models, func(model map[string]any) bool {
		id, _ := model["id"].(string)
		return !slices.Contains(modelRegistry.GetModelProviders(id), provider)
	})
}
