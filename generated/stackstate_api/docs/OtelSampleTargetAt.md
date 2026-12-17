# OtelSampleTargetAt

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Timestamp** | **int64** | Date/time representation in milliseconds since epoch (1970-01-01 00:00:00) | 
**OffsetNanos** | **int64** | Offset in nanoseconds (relative to the timestamp). Especially useful when comparing start and/or end times of spans, for example when rendering a trace chart. | 

## Methods

### NewOtelSampleTargetAt

`func NewOtelSampleTargetAt(timestamp int64, offsetNanos int64, ) *OtelSampleTargetAt`

NewOtelSampleTargetAt instantiates a new OtelSampleTargetAt object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelSampleTargetAtWithDefaults

`func NewOtelSampleTargetAtWithDefaults() *OtelSampleTargetAt`

NewOtelSampleTargetAtWithDefaults instantiates a new OtelSampleTargetAt object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTimestamp

`func (o *OtelSampleTargetAt) GetTimestamp() int64`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *OtelSampleTargetAt) GetTimestampOk() (*int64, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *OtelSampleTargetAt) SetTimestamp(v int64)`

SetTimestamp sets Timestamp field to given value.


### GetOffsetNanos

`func (o *OtelSampleTargetAt) GetOffsetNanos() int64`

GetOffsetNanos returns the OffsetNanos field if non-nil, zero value otherwise.

### GetOffsetNanosOk

`func (o *OtelSampleTargetAt) GetOffsetNanosOk() (*int64, bool)`

GetOffsetNanosOk returns a tuple with the OffsetNanos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffsetNanos

`func (o *OtelSampleTargetAt) SetOffsetNanos(v int64)`

SetOffsetNanos sets OffsetNanos field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


