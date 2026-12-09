# OtelSamplesRequestAllOf

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Input** | [**OtelQueryInput**](OtelQueryInput.md) |  | 
**Target** | [**OtelSampleTarget**](OtelSampleTarget.md) |  | 
**MaxRecords** | **int32** | Maximum requested records; server count and byte limits also apply. | 

## Methods

### NewOtelSamplesRequestAllOf

`func NewOtelSamplesRequestAllOf(input OtelQueryInput, target OtelSampleTarget, maxRecords int32, ) *OtelSamplesRequestAllOf`

NewOtelSamplesRequestAllOf instantiates a new OtelSamplesRequestAllOf object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelSamplesRequestAllOfWithDefaults

`func NewOtelSamplesRequestAllOfWithDefaults() *OtelSamplesRequestAllOf`

NewOtelSamplesRequestAllOfWithDefaults instantiates a new OtelSamplesRequestAllOf object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInput

`func (o *OtelSamplesRequestAllOf) GetInput() OtelQueryInput`

GetInput returns the Input field if non-nil, zero value otherwise.

### GetInputOk

`func (o *OtelSamplesRequestAllOf) GetInputOk() (*OtelQueryInput, bool)`

GetInputOk returns a tuple with the Input field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInput

`func (o *OtelSamplesRequestAllOf) SetInput(v OtelQueryInput)`

SetInput sets Input field to given value.


### GetTarget

`func (o *OtelSamplesRequestAllOf) GetTarget() OtelSampleTarget`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *OtelSamplesRequestAllOf) GetTargetOk() (*OtelSampleTarget, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *OtelSamplesRequestAllOf) SetTarget(v OtelSampleTarget)`

SetTarget sets Target field to given value.


### GetMaxRecords

`func (o *OtelSamplesRequestAllOf) GetMaxRecords() int32`

GetMaxRecords returns the MaxRecords field if non-nil, zero value otherwise.

### GetMaxRecordsOk

`func (o *OtelSamplesRequestAllOf) GetMaxRecordsOk() (*int32, bool)`

GetMaxRecordsOk returns a tuple with the MaxRecords field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxRecords

`func (o *OtelSamplesRequestAllOf) SetMaxRecords(v int32)`

SetMaxRecords sets MaxRecords field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


