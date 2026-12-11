# OtelSamplesRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Query** | **string** | The query text. | 
**LanguageVersion** | Pointer to **string** | The query language version. If omitted, version 1 is used. | [optional] [default to "1"]
**Input** | [**OtelQueryInput**](OtelQueryInput.md) |  | 
**Target** | [**OtelSampleTarget**](OtelSampleTarget.md) |  | 
**MaxRecords** | **int32** | Maximum requested records; server count and byte limits also apply. | 

## Methods

### NewOtelSamplesRequest

`func NewOtelSamplesRequest(query string, input OtelQueryInput, target OtelSampleTarget, maxRecords int32, ) *OtelSamplesRequest`

NewOtelSamplesRequest instantiates a new OtelSamplesRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelSamplesRequestWithDefaults

`func NewOtelSamplesRequestWithDefaults() *OtelSamplesRequest`

NewOtelSamplesRequestWithDefaults instantiates a new OtelSamplesRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuery

`func (o *OtelSamplesRequest) GetQuery() string`

GetQuery returns the Query field if non-nil, zero value otherwise.

### GetQueryOk

`func (o *OtelSamplesRequest) GetQueryOk() (*string, bool)`

GetQueryOk returns a tuple with the Query field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuery

`func (o *OtelSamplesRequest) SetQuery(v string)`

SetQuery sets Query field to given value.


### GetLanguageVersion

`func (o *OtelSamplesRequest) GetLanguageVersion() string`

GetLanguageVersion returns the LanguageVersion field if non-nil, zero value otherwise.

### GetLanguageVersionOk

`func (o *OtelSamplesRequest) GetLanguageVersionOk() (*string, bool)`

GetLanguageVersionOk returns a tuple with the LanguageVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguageVersion

`func (o *OtelSamplesRequest) SetLanguageVersion(v string)`

SetLanguageVersion sets LanguageVersion field to given value.

### HasLanguageVersion

`func (o *OtelSamplesRequest) HasLanguageVersion() bool`

HasLanguageVersion returns a boolean if a field has been set.

### GetInput

`func (o *OtelSamplesRequest) GetInput() OtelQueryInput`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *OtelSamplesRequest) GetInputOk() (*OtelQueryInput, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *OtelSamplesRequest) SetInput(v OtelQueryInput)`

SetInput sets Input field to given value.


### GetTarget

`func (o *OtelSamplesRequest) GetTarget() OtelSampleTarget`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *OtelSamplesRequest) GetTargetOk() (*OtelSampleTarget, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *OtelSamplesRequest) SetTarget(v OtelSampleTarget)`

SetTarget sets Target field to given value.


### GetMaxRecords

`func (o *OtelSamplesRequest) GetMaxRecords() int32`

GetMaxRecords returns the MaxRecords field if non-nil, zero value otherwise.

### GetMaxRecordsOk

`func (o *OtelSamplesRequest) GetMaxRecordsOk() (*int32, bool)`

GetMaxRecordsOk returns a tuple with the MaxRecords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxRecords

`func (o *OtelSamplesRequest) SetMaxRecords(v int32)`

SetMaxRecords sets MaxRecords field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


