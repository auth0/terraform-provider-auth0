package resourceserver

import (
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/auth0/go-auth0/management"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/auth0/terraform-provider-auth0/internal/config"
)

const (
	testDefaultPolicyID = "019b76da-a800-73c9-b656-b349ae415c17"
	testResourceID      = "rs_1"
)

// objectWith returns a full resource value: attributes are null and blocks are empty lists, as in a real config.
func objectWith(overrides map[string]cty.Value) cty.Value {
	block := schema.InternalMap(NewResource().Schema).CoreConfigSchema()

	values := make(map[string]cty.Value)
	for name, attrType := range block.ImpliedType().AttributeTypes() {
		switch {
		case block.BlockTypes[name] != nil && attrType.IsListType():
			values[name] = cty.ListValEmpty(attrType.ElementType())
		case block.BlockTypes[name] != nil && attrType.IsSetType():
			values[name] = cty.SetValEmpty(attrType.ElementType())
		default:
			values[name] = cty.NullVal(attrType)
		}
	}
	maps.Copy(values, overrides)

	return cty.ObjectVal(values)
}

func policyBlock(policyID cty.Value) cty.Value {
	return cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{"policy_id": policyID})})
}

// scenario describes one apply of the My Account API resource server.
type scenario struct {
	name string
	// stateAttrs is the flatmap prior state. Nil means the resource is being created.
	stateAttrs map[string]string
	// stateName decides whether the resource server is the My Account API.
	stateName string
	config    map[string]cty.Value
}

func (s scenario) isCreate() bool {
	return s.stateAttrs == nil
}

func (s scenario) prior() *terraform.InstanceState {
	state := &terraform.InstanceState{RawConfig: objectWith(s.config)}
	if s.isCreate() {
		return state
	}

	state.ID = testResourceID
	state.Attributes = s.stateAttrs
	state.RawState = objectWith(map[string]cty.Value{"name": cty.StringVal(s.stateName)})

	return state
}

// plan runs the same diff Terraform runs on plan, so DiffSuppressFunc and CustomizeDiff are included.
func (s scenario) plan(t *testing.T) *terraform.InstanceDiff {
	t.Helper()

	resource := NewResource()
	block := schema.InternalMap(resource.Schema).CoreConfigSchema()
	state := s.prior()

	diff, err := resource.SimpleDiff(
		context.Background(),
		state,
		terraform.NewResourceConfigShimmed(state.RawConfig, block),
		nil,
	)
	require.NoError(t, err)

	if diff == nil {
		diff = &terraform.InstanceDiff{Attributes: map[string]*terraform.ResourceAttrDiff{}}
	}
	diff.RawConfig = state.RawConfig
	diff.RawState = state.RawState

	return diff
}

func (s scenario) data(t *testing.T) *schema.ResourceData {
	t.Helper()

	data, err := schema.InternalMap(NewResource().Schema).Data(s.prior(), s.plan(t))
	require.NoError(t, err)

	if s.isCreate() {
		data.MarkNewResource()
	} else {
		data.SetId(testResourceID)
	}

	return data
}

var (
	policyInStateBlockOmitted = scenario{
		name:       "block omitted, policy in state",
		stateAttrs: map[string]string{"authorization_policy.#": "1", "authorization_policy.0.policy_id": testDefaultPolicyID},
		stateName:  auth0MyAccountAPIName,
	}
	policyInStateBlockEmpty = scenario{
		name:       "empty block, policy in state",
		stateAttrs: map[string]string{"authorization_policy.#": "1", "authorization_policy.0.policy_id": testDefaultPolicyID},
		stateName:  auth0MyAccountAPIName,
		config:     map[string]cty.Value{"authorization_policy": policyBlock(cty.NullVal(cty.String))},
	}
	policyInStateBlockSet = scenario{
		name:       "same policy_id as state",
		stateAttrs: map[string]string{"authorization_policy.#": "1", "authorization_policy.0.policy_id": testDefaultPolicyID},
		stateName:  auth0MyAccountAPIName,
		config:     map[string]cty.Value{"authorization_policy": policyBlock(cty.StringVal(testDefaultPolicyID))},
	}
	noPolicyInStateBlockEmpty = scenario{
		name:       "empty block, no policy in state",
		stateAttrs: map[string]string{"authorization_policy.#": "0"},
		stateName:  auth0MyAccountAPIName,
		config:     map[string]cty.Value{"authorization_policy": policyBlock(cty.NullVal(cty.String))},
	}
	noPolicyInStateBlockSet = scenario{
		name:       "policy_id set, no policy in state",
		stateAttrs: map[string]string{"authorization_policy.#": "0"},
		stateName:  auth0MyAccountAPIName,
		config:     map[string]cty.Value{"authorization_policy": policyBlock(cty.StringVal(testDefaultPolicyID))},
	}
)

func TestIsEmptyAuthorizationPolicyBlock(t *testing.T) {
	blockType := cty.List(cty.Object(map[string]cty.Type{"policy_id": cty.String}))

	testCases := []struct {
		name     string
		config   cty.Value
		expected bool
	}{
		{"empty block", policyBlock(cty.NullVal(cty.String)), true},
		{"block with policy_id", policyBlock(cty.StringVal(testDefaultPolicyID)), false},
		{"block with unknown policy_id", policyBlock(cty.UnknownVal(cty.String)), false},
		{"omitted block", cty.ListValEmpty(blockType.ElementType()), false},
		{"null block", cty.NullVal(blockType), false},
		{"unknown block", cty.UnknownVal(blockType), false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.expected, isEmptyAuthorizationPolicyBlock(testCase.config))
		})
	}
}

func TestAuthorizationPolicyPlan(t *testing.T) {
	testCases := []struct {
		scenario scenario
		// Keys expected in the diff.
		expectedKeys []string
		// Expected result of isAuthorizationPolicyNull.
		expectedNull bool
		// Whether the update request carries a policy.
		expectedPolicySent bool
	}{
		{policyInStateBlockOmitted, nil, false, false},
		{policyInStateBlockSet, nil, false, false},
		{policyInStateBlockEmpty, []string{"authorization_policy.0.policy_id"}, true, false},
		{noPolicyInStateBlockEmpty, nil, false, false},
		{noPolicyInStateBlockSet, []string{"authorization_policy.#", "authorization_policy.0.policy_id"}, false, true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.scenario.name, func(t *testing.T) {
			diff := testCase.scenario.plan(t)

			var keys []string
			for key := range diff.Attributes {
				if strings.HasPrefix(key, "authorization_policy") {
					keys = append(keys, key)
				}
			}
			assert.ElementsMatch(t, testCase.expectedKeys, keys)

			data := testCase.scenario.data(t)
			assert.Equal(t, len(testCase.expectedKeys) > 0, data.HasChange("authorization_policy"))
			assert.Equal(t, testCase.expectedNull, isAuthorizationPolicyNull(data))
			assert.Equal(t, testCase.expectedPolicySent, expandAuthorizationPolicy(data) != nil)
		})
	}
}

func TestIsAuthorizationPolicyNullOnlyForAnEmptyBlock(t *testing.T) {
	t.Run("create with an omitted block", func(t *testing.T) {
		assert.False(t, isAuthorizationPolicyNull(scenario{}.data(t)))
	})

	t.Run("create with an empty block", func(t *testing.T) {
		data := scenario{config: map[string]cty.Value{"authorization_policy": policyBlock(cty.NullVal(cty.String))}}.data(t)

		assert.True(t, isAuthorizationPolicyNull(data))
	})
}

func TestExpandResourceServerName(t *testing.T) {
	update := func(stateName string, config map[string]cty.Value) scenario {
		return scenario{stateAttrs: map[string]string{"name": stateName}, stateName: stateName, config: config}
	}

	t.Run("create sends the configured name", func(t *testing.T) {
		data := scenario{config: map[string]cty.Value{"name": cty.StringVal("custom")}}.data(t)

		assert.Equal(t, "custom", expandResourceServer(data).GetName())
	})

	t.Run("update of the My Account API does not send the name", func(t *testing.T) {
		data := update(auth0MyAccountAPIName, map[string]cty.Value{"name": cty.StringVal("custom")}).data(t)

		assert.Nil(t, expandResourceServer(data).Name)
	})

	t.Run("update of another resource server sends the configured name", func(t *testing.T) {
		data := update("My API", map[string]cty.Value{"name": cty.StringVal("My API 2")}).data(t)

		assert.Equal(t, "My API 2", expandResourceServer(data).GetName())
	})
}

type recordedRequest struct {
	Method string
	Path   string
	Body   map[string]interface{}
}

type fakeAPI struct {
	mu       sync.Mutex
	requests []recordedRequest
}

func (f *fakeAPI) recorded() []recordedRequest {
	f.mu.Lock()
	defer f.mu.Unlock()

	return append([]recordedRequest(nil), f.requests...)
}

// newFakeAPI serves a My Account API resource server that holds policyInResponse, or no policy when empty.
func newFakeAPI(t *testing.T, policyInResponse string) (*config.Config, *fakeAPI) {
	t.Helper()

	api := &fakeAPI{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)

		request := recordedRequest{Method: r.Method, Path: r.URL.Path}
		if len(raw) > 0 {
			require.NoError(t, json.Unmarshal(raw, &request.Body))
		}
		api.mu.Lock()
		api.requests = append(api.requests, request)
		api.mu.Unlock()

		body := map[string]interface{}{
			"id":         testResourceID,
			"name":       auth0MyAccountAPIName,
			"identifier": "https://tenant.example.com/me/",
			"is_system":  true,
		}
		if policyInResponse != "" {
			body["authorization_policy"] = map[string]interface{}{"policy_id": policyInResponse}
		}

		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
		}
		require.NoError(t, json.NewEncoder(w).Encode(body))
	}))
	t.Cleanup(server.Close)

	client, err := management.New(strings.TrimPrefix(server.URL, "http://"),
		management.WithStaticToken("test-token"), management.WithInsecure())
	require.NoError(t, err)

	return config.New(client), api
}

func nullPolicyPatches(requests []recordedRequest) int {
	count := 0
	for _, request := range requests {
		if value, found := request.Body["authorization_policy"]; request.Method == http.MethodPatch && found && value == nil {
			count++
		}
	}

	return count
}

func TestCreateResourceServerAuthorizationPolicy(t *testing.T) {
	createWith := func(t *testing.T, policyInResponse string, config map[string]cty.Value) []recordedRequest {
		t.Helper()

		meta, api := newFakeAPI(t, policyInResponse)
		data := scenario{config: config}.data(t)

		diags := createResourceServer(context.Background(), data, meta)
		require.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)

		return api.recorded()
	}

	emptyBlock := map[string]cty.Value{"authorization_policy": policyBlock(cty.NullVal(cty.String))}

	t.Run("an empty block removes the default policy with a null PATCH", func(t *testing.T) {
		requests := createWith(t, testDefaultPolicyID, emptyBlock)

		assert.Equal(t, 1, nullPolicyPatches(requests))
		assert.Equal(t, http.MethodPost, requests[0].Method)
	})

	t.Run("an omitted block keeps the default policy", func(t *testing.T) {
		requests := createWith(t, testDefaultPolicyID, nil)

		assert.Zero(t, nullPolicyPatches(requests))
	})

	t.Run("a policy_id is sent in the create request and never cleared", func(t *testing.T) {
		requests := createWith(t, testDefaultPolicyID, map[string]cty.Value{
			"authorization_policy": policyBlock(cty.StringVal(testDefaultPolicyID)),
		})

		assert.Zero(t, nullPolicyPatches(requests))
		assert.Equal(t, map[string]interface{}{"policy_id": testDefaultPolicyID}, requests[0].Body["authorization_policy"])
	})

	t.Run("an empty block sends nothing when the API added no policy", func(t *testing.T) {
		requests := createWith(t, "", emptyBlock)

		assert.Zero(t, nullPolicyPatches(requests))
	})
}

func TestUpdateResourceServerAuthorizationPolicy(t *testing.T) {
	updateWith := func(t *testing.T, s scenario) []recordedRequest {
		t.Helper()

		meta, api := newFakeAPI(t, "")
		diags := updateResourceServer(context.Background(), s.data(t), meta)
		require.False(t, diags.HasError(), "unexpected diagnostics: %v", diags)

		return api.recorded()
	}

	t.Run("an empty block removes the policy with a null PATCH", func(t *testing.T) {
		requests := updateWith(t, policyInStateBlockEmpty)

		require.Len(t, requests, 3)
		assert.Equal(t, 1, nullPolicyPatches(requests))
		assert.Equal(t, map[string]interface{}{"authorization_policy": nil}, requests[1].Body)
		assert.NotContains(t, requests[0].Body, "name")
		assert.NotContains(t, requests[0].Body, "authorization_policy")
	})

	t.Run("an omitted block does not touch the policy", func(t *testing.T) {
		requests := updateWith(t, policyInStateBlockOmitted)

		assert.Zero(t, nullPolicyPatches(requests))
		assert.NotContains(t, requests[0].Body, "authorization_policy")
		assert.NotContains(t, requests[0].Body, "name")
	})

	t.Run("an empty block does not send null again once the policy is removed", func(t *testing.T) {
		requests := updateWith(t, noPolicyInStateBlockEmpty)

		assert.Zero(t, nullPolicyPatches(requests))
	})

	t.Run("a new policy_id is sent and never cleared", func(t *testing.T) {
		requests := updateWith(t, noPolicyInStateBlockSet)

		assert.Zero(t, nullPolicyPatches(requests))
		assert.Equal(t, map[string]interface{}{"policy_id": testDefaultPolicyID}, requests[0].Body["authorization_policy"])
		assert.NotContains(t, requests[0].Body, "name")
	})
}
