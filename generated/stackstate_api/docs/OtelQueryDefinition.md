# OtelQueryDefinition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Query** | **string** | The query text. | 
**LanguageVersion** | Pointer to **string** | The query language version. If omitted, version 1 is used. | [optional] [default to "1"]

## Methods

### NewOtelQueryDefinition

`func NewOtelQueryDefinition(query string, ) *OtelQueryDefinition`

NewOtelQueryDefinition instantiates a new OtelQueryDefinition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryDefinitionWithDefaults

`func NewOtelQueryDefinitionWithDefaults() *OtelQueryDefinition`

NewOtelQueryDefinitionWithDefaults instantiates a new OtelQueryDefinition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuery

`func (o *OtelQueryDefinition) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *OtelQueryDefinition) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *OtelQueryDefinition) SetQuery(v string)`

SetQuery sets Query field to given value.


### GetLanguageVersion

`func (o *OtelQueryDefinition) GetLanguageVersion() string`

GetLanguageVersion returns the LanguageVersion field if non-nil, zero value otherwise.

### GetLanguageVersionOk

`func (o *OtelQueryDefinition) GetLanguageVersionOk() (*string, bool)`

GetLanguageVersionOk returns a tuple with the LanguageVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageVersion

`func (o *OtelQueryDefinition) SetLanguageVersion(v string)`

SetLanguageVersion sets LanguageVersion field to given value.

### HasLanguageVersion

`func (o *OtelQueryDefinition) HasLanguageVersion() bool`

HasLanguageVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


