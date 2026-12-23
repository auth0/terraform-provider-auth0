package connection

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/auth0/go-auth0/management"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetAllEnabledClientsReadsTheLargestPages(t *testing.T) {
	const total = 2500
	const defaultPageSize = 50

	requests := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++

		start, _ := strconv.Atoi(r.URL.Query().Get("from"))
		take, err := strconv.Atoi(r.URL.Query().Get("take"))
		if err != nil {
			take = defaultPageSize
		}
		end := min(start+take, total)

		clients := []map[string]string{}
		for i := start; i < end; i++ {
			clients = append(clients, map[string]string{"client_id": fmt.Sprintf("client_%d", i)})
		}

		response := map[string]interface{}{"clients": clients}
		if end < total {
			response["next"] = strconv.Itoa(end)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))
	t.Cleanup(server.Close)

	api, err := management.New(
		strings.TrimPrefix(server.URL, "http://"),
		management.WithStaticToken("test-token"),
		management.WithInsecure(),
	)
	require.NoError(t, err)

	enabledClients, err := GetAllEnabledClients(context.Background(), api, "con_1")

	require.NoError(t, err)
	require.Len(t, enabledClients.GetClients(), total)
	assert.Equal(t, "client_2499", enabledClients.GetClients()[total-1].GetClientID())
	assert.Equal(t, 3, requests)
}
