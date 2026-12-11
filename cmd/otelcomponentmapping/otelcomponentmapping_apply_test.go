package otelcomponentmapping_test

import (
	"errors"
	"os"
	"testing"

	"github.com/stackvista/stackstate-cli/cmd/otelcomponentmapping"
	"github.com/stackvista/stackstate-cli/generated/stackstate_api"
	"github.com/stackvista/stackstate-cli/internal/di"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func createTempYamlFile(t *testing.T, content string) string {
	t.Helper()
	tmpfile, err := os.CreateTemp(os.TempDir(), "test_componentmapping_*.yaml")
	if err != nil {
		panic(err)
	}

	_, err = tmpfile.Write([]byte(content))
	assert.NoError(t, err)
	tmpfile.Close()
	return tmpfile.Name()
}

func toOtelMappingItem(m stackstate_api.OtelComponentMapping) stackstate_api.OtelMappingItem {
	return stackstate_api.OtelMappingItem{
		Name:       m.Name,
		Identifier: &m.Identifier,
	}
}

func TestOtelComponentMappingApply_SuccessYaml(t *testing.T) {
	cli := di.NewMockDeps(t)
	cmd := otelcomponentmapping.OtelComponentMappingApplyCommand(&cli.Deps)
	mapping := stackstate_api.OtelComponentMapping{
		Name:       "my-mapping",
		Identifier: "urn:otel:component:foo",
	}
	yamlContent, err := yaml.Marshal(mapping)
	assert.NoError(t, err)
	tmpFile := createTempYamlFile(t, string(yamlContent))
	defer os.Remove(tmpFile)

	want := toOtelMappingItem(mapping)
	cli.MockClient.ApiMocks.OtelMappingApi.UpsertOtelComponentMappingsResponse.Result = want

	di.ExecuteCommandWithContextUnsafe(&cli.Deps, cmd, "-f", tmpFile)

	assert.Len(t, *cli.MockClient.ApiMocks.OtelMappingApi.UpsertOtelComponentMappingsCalls, 1)
	upsertCall := (*cli.MockClient.ApiMocks.OtelMappingApi.UpsertOtelComponentMappingsCalls)[0]
	assert.Equal(t, mapping.Identifier, upsertCall.PupsertOtelComponentMappingsRequest.Identifier)
	assert.Equal(t, mapping.Name, upsertCall.PupsertOtelComponentMappingsRequest.Name)
}

func TestOtelComponentMappingApply_SendsProperties(t *testing.T) {
	cli := di.NewMockDeps(t)
	cmd := otelcomponentmapping.OtelComponentMappingApplyCommand(&cli.Deps)
	tmpFile := createTempYamlFile(t, `name: my-mapping
identifier: urn:otel:component:foo
output:
  optional:
    properties:
      - kind: entries
        source: "resource.attributes"
        keyPattern: "process\\.runtime\\.(.*)"
        targetTemplate: "runtime.${1}"
      - kind: value
        source: "resource.attributes['host.name']"
        target: "host"
`)
	defer os.Remove(tmpFile)

	cli.MockClient.ApiMocks.OtelMappingApi.UpsertOtelComponentMappingsResponse.Result = stackstate_api.OtelMappingItem{}

	di.ExecuteCommandWithContextUnsafe(&cli.Deps, cmd, "-f", tmpFile)

	upsertCall := (*cli.MockClient.ApiMocks.OtelMappingApi.UpsertOtelComponentMappingsCalls)[0]
	properties := upsertCall.PupsertOtelComponentMappingsRequest.Output.Optional.Properties
	require.Len(t, properties, 2)
	require.NotNil(t, properties[0].OtelEntriesMapping)
	assert.Equal(t, "resource.attributes", properties[0].OtelEntriesMapping.Source)
	assert.Equal(t, "process\\.runtime\\.(.*)", properties[0].OtelEntriesMapping.GetKeyPattern())
	assert.Equal(t, "runtime.${1}", properties[0].OtelEntriesMapping.GetTargetTemplate())
	require.NotNil(t, properties[1].OtelValueMapping)
	assert.Equal(t, "host", properties[1].OtelValueMapping.Target)
}

func TestOtelComponentMappingApply_SendsTagsInBothForms(t *testing.T) {
	cli := di.NewMockDeps(t)
	cmd := otelcomponentmapping.OtelComponentMappingApplyCommand(&cli.Deps)
	tmpFile := createTempYamlFile(t, `name: my-mapping
identifier: urn:otel:component:foo
output:
  optional:
    tags:
      - kind: entries
        source: "resource.attributes"
        keyPattern: "^label\\.(.*)$"
        targetTemplate: "${1}"
      - source: "resource.attributes"
        pattern: "^label\\.(.*)$"
        target: "${1}"
`)
	defer os.Remove(tmpFile)

	cli.MockClient.ApiMocks.OtelMappingApi.UpsertOtelComponentMappingsResponse.Result = stackstate_api.OtelMappingItem{}

	di.ExecuteCommandWithContextUnsafe(&cli.Deps, cmd, "-f", tmpFile)

	upsertCall := (*cli.MockClient.ApiMocks.OtelMappingApi.UpsertOtelComponentMappingsCalls)[0]
	tags := upsertCall.PupsertOtelComponentMappingsRequest.Output.Optional.Tags
	require.Len(t, tags, 2)
	assert.Equal(t, "entries", tags[0].GetKind())
	assert.Equal(t, "${1}", tags[0].GetTargetTemplate())
	assert.False(t, tags[1].HasKind())
	assert.Equal(t, "^label\\.(.*)$", tags[1].GetPattern())
	assert.Equal(t, "${1}", tags[1].GetTarget())
}

func TestOtelComponentMappingApply_SuccessJson(t *testing.T) {
	cli := di.NewMockDeps(t)
	cmd := otelcomponentmapping.OtelComponentMappingApplyCommand(&cli.Deps)
	mapping := stackstate_api.OtelComponentMapping{
		Name:       "my-mapping",
		Identifier: "urn:otel:component:foo",
	}
	yamlContent, err := yaml.Marshal(mapping)
	assert.NoError(t, err)
	tmpFile := createTempYamlFile(t, string(yamlContent))
	defer os.Remove(tmpFile)

	want := toOtelMappingItem(mapping)
	cli.MockClient.ApiMocks.OtelMappingApi.UpsertOtelComponentMappingsResponse.Result = want

	di.ExecuteCommandWithContextUnsafe(&cli.Deps, cmd, "-f", tmpFile, "-o", "json")

	assert.Len(t, *cli.MockClient.ApiMocks.OtelMappingApi.UpsertOtelComponentMappingsCalls, 1)

	output := *cli.MockPrinter.PrintJsonCalls
	assert.Len(t, output, 1)
	val, ok := output[0]["otel_component_mapping"]
	assert.True(t, ok)
	actualPtr, ok := val.(*stackstate_api.OtelMappingItem)
	if ok {
		assert.Equal(t, &want, actualPtr)
	} else {
		actualVal, ok := val.(stackstate_api.OtelMappingItem)
		require.True(t, ok, "PrintJsonCalls type is not OtelMappingItem or *OtelMappingItem")
		assert.Equal(t, want, actualVal)
	}
}

func TestOtelComponentMappingApply_FileNotFound(t *testing.T) {
	cli := di.NewMockDeps(t)
	cmd := otelcomponentmapping.OtelComponentMappingApplyCommand(&cli.Deps)
	badPath := "/not/a/real/path.yaml"
	require.Panics(t, func() {
		di.ExecuteCommandWithContextUnsafe(&cli.Deps, cmd, "-f", badPath)
	}, "expected panic for missing file during apply command execution")
}

func TestOtelComponentMappingApply_WrongExtension(t *testing.T) {
	cli := di.NewMockDeps(t)
	cmd := otelcomponentmapping.OtelComponentMappingApplyCommand(&cli.Deps)
	tmpFile := createTempYamlFile(t, "irrelevant-content")
	newPath := tmpFile + ".txt"
	err := os.Rename(tmpFile, newPath)
	assert.NoError(t, err)
	defer os.Remove(newPath)
	require.Panics(t, func() {
		di.ExecuteCommandWithContextUnsafe(&cli.Deps, cmd, "-f", newPath)
	}, "expected panic for wrong extension during apply command execution")
}

func TestOtelComponentMappingApply_InvalidYaml(t *testing.T) {
	cli := di.NewMockDeps(t)
	cmd := otelcomponentmapping.OtelComponentMappingApplyCommand(&cli.Deps)
	tmpFile := createTempYamlFile(t, "not: [valid, yaml,,,")
	defer os.Remove(tmpFile)
	require.Panics(t, func() {
		di.ExecuteCommandWithContextUnsafe(&cli.Deps, cmd, "-f", tmpFile)
	}, "expected panic for invalid YAML during apply command execution")
}

func TestOtelComponentMappingApply_ApiError(t *testing.T) {
	cli := di.NewMockDeps(t)
	cmd := otelcomponentmapping.OtelComponentMappingApplyCommand(&cli.Deps)
	mapping := stackstate_api.OtelComponentMapping{
		Name:       "my-mapping",
		Identifier: "urn:otel:component:foo",
	}
	yamlContent, err := yaml.Marshal(mapping)
	assert.NoError(t, err)
	tmpFile := createTempYamlFile(t, string(yamlContent))
	defer os.Remove(tmpFile)

	cli.MockClient.ApiMocks.OtelMappingApi.UpsertOtelComponentMappingsResponse.Error = errors.New("api failure")

	require.Panics(t, func() {
		di.ExecuteCommandWithContextUnsafe(&cli.Deps, cmd, "-f", tmpFile)
	}, "expected panic for API error during apply command execution")
}
