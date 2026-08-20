/*
 * Copyright 2025 CloudWeGo Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package claude

import (
	"encoding/json"
	"testing"

	"github.com/cloudwego/eino/schema"
	"github.com/eino-contrib/jsonschema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToolInputSchemaFromJSONSchema_PreservesRootKeywords(t *testing.T) {
	raw := []byte(`{
		"type": "object",
		"properties": {
			"rationale": {"type": "string"},
			"input": {"type": "object", "additionalProperties": false}
		},
		"required": ["rationale", "input"],
		"additionalProperties": false,
		"description": "closed envelope"
	}`)
	s := &jsonschema.Schema{}
	require.NoError(t, json.Unmarshal(raw, s))

	inputSchema, err := toolInputSchemaFromJSONSchema(s)
	require.NoError(t, err)
	assert.Equal(t, false, inputSchema.ExtraFields["additionalProperties"])
	assert.Equal(t, "closed envelope", inputSchema.ExtraFields["description"])
	assert.NotNil(t, inputSchema.Properties)
	assert.Equal(t, []string{"rationale", "input"}, inputSchema.Required)

	wire, err := json.Marshal(inputSchema)
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(wire, &decoded))
	assert.Equal(t, false, decoded["additionalProperties"])
	assert.Equal(t, "closed envelope", decoded["description"])
	assert.Equal(t, "object", decoded["type"])
}

func TestToAnthropicToolParam_PreservesAdditionalPropertiesOnBedrock(t *testing.T) {
	raw := []byte(`{
		"type": "object",
		"properties": {"query": {"type": "string"}},
		"required": ["query"],
		"additionalProperties": false
	}`)
	s := &jsonschema.Schema{}
	require.NoError(t, json.Unmarshal(raw, s))
	paramsOneOf := schema.NewParamsOneOfByJSONSchema(s)

	cm := &ChatModel{byBedrock: true}
	tools, err := cm.toAnthropicToolParam([]*schema.ToolInfo{{
		Name:        "search",
		Desc:        "search docs",
		ParamsOneOf: paramsOneOf,
	}})
	require.NoError(t, err)
	require.Len(t, tools, 1)
	require.NotNil(t, tools[0].OfTool)

	wire, err := json.Marshal(tools[0].OfTool)
	require.NoError(t, err)
	assert.NotContains(t, string(wire), `"strict":true`)

	schemaWire := tools[0].OfTool.InputSchema
	assert.Equal(t, false, schemaWire.ExtraFields["additionalProperties"])
}

func TestToAnthropicToolParam_SetsStrictOnDirectAnthropic(t *testing.T) {
	raw := []byte(`{
		"type": "object",
		"properties": {"query": {"type": "string"}},
		"required": ["query"],
		"additionalProperties": false
	}`)
	s := &jsonschema.Schema{}
	require.NoError(t, json.Unmarshal(raw, s))
	paramsOneOf := schema.NewParamsOneOfByJSONSchema(s)

	cm := &ChatModel{byBedrock: false}
	tools, err := cm.toAnthropicToolParam([]*schema.ToolInfo{{
		Name:        "search",
		Desc:        "search docs",
		ParamsOneOf: paramsOneOf,
		Extra:       map[string]any{"strict": true},
	}})
	require.NoError(t, err)
	require.Len(t, tools, 1)
	require.NotNil(t, tools[0].OfTool)
	assert.True(t, tools[0].OfTool.Strict.Value)
}

func TestToAnthropicToolParam_OmitsStrictOnBedrockEvenWhenRequested(t *testing.T) {
	raw := []byte(`{
		"type": "object",
		"properties": {"query": {"type": "string"}},
		"required": ["query"]
	}`)
	s := &jsonschema.Schema{}
	require.NoError(t, json.Unmarshal(raw, s))
	paramsOneOf := schema.NewParamsOneOfByJSONSchema(s)

	cm := &ChatModel{byBedrock: true}
	tools, err := cm.toAnthropicToolParam([]*schema.ToolInfo{{
		Name:        "search",
		ParamsOneOf: paramsOneOf,
		Extra:       map[string]any{"strict": true},
	}})
	require.NoError(t, err)
	require.NotNil(t, tools[0].OfTool)
	assert.False(t, tools[0].OfTool.Strict.Valid())
}
