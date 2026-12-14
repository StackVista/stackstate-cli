# OtelQueryRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Query** | **string** | The query text. | 
**LanguageVersion** | Pointer to **string** | The query language version. If omitted, version 1 is used. | [optional] [default to "1"]
**Input** | [**OtelQueryInput**](OtelQueryInput.md) |  | 
**Options** | Pointer to [**OtelQueryOptions**](OtelQueryOptions.md) |  | [optional] 

## Methods

### NewOtelQueryRequest

`func NewOtelQueryRequest(query string, input OtelQueryInput, ) *OtelQueryRequest`

NewOtelQueryRequest instantiates a new OtelQueryRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryRequestWithDefaults

`func NewOtelQueryRequestWithDefaults() *OtelQueryRequest`

NewOtelQueryRequestWithDefaults instantiates a new OtelQueryRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuery

`func (o *OtelQueryRequest) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *OtelQueryRequest) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *OtelQueryRequest) SetQuery(v string)`

SetQuery sets Query field to given value.


### GetLanguageVersion

`func (o *OtelQueryRequest) GetLanguageVersion() string`

GetLanguageVersion returns the LanguageVersion field if non-nil, zero value otherwise.

### GetLanguageVersionOk

`func (o *OtelQueryRequest) GetLanguageVersionOk() (*string, bool)`

GetLanguageVersionOk returns a tuple with the LanguageVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageVersion

`func (o *OtelQueryRequest) SetLanguageVersion(v string)`

SetLanguageVersion sets LanguageVersion field to given value.

### HasLanguageVersion

`func (o *OtelQueryRequest) HasLanguageVersion() bool`

HasLanguageVersion returns a boolean if a field has been set.

### GetInput

`func (o *OtelQueryRequest) GetInput() OtelQueryInput`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *OtelQueryRequest) GetInputOk() (*OtelQueryInput, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *OtelQueryRequest) SetInput(v OtelQueryInput)`

SetInput sets Input field to given value.


### GetOptions

`func (o *OtelQueryRequest) GetOptions() OtelQueryOptions`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *OtelQueryRequest) GetOptionsOk() (*OtelQueryOptions, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *OtelQueryRequest) SetOptions(v OtelQueryOptions)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *OtelQueryRequest) HasOptions() bool`

HasOptions returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


