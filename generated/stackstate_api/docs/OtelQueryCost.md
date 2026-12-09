# OtelQueryCost

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ReadRows** | **int64** |  | 
**ReadBytes** | **int64** |  | 
**ElapsedNanos** | **int64** |  | 

## Methods

### NewOtelQueryCost

`func NewOtelQueryCost(readRows int64, readBytes int64, elapsedNanos int64, ) *OtelQueryCost`

NewOtelQueryCost instantiates a new OtelQueryCost object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryCostWithDefaults

`func NewOtelQueryCostWithDefaults() *OtelQueryCost`

NewOtelQueryCostWithDefaults instantiates a new OtelQueryCost object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReadRows

`func (o *OtelQueryCost) GetReadRows() int64`

GetReadRows returns the ReadRows field if non-nil, zero value otherwise.

### GetReadRowsOk

`func (o *OtelQueryCost) GetReadRowsOk() (*int64, bool)`

GetReadRowsOk returns a tuple with the ReadRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadRows

`func (o *OtelQueryCost) SetReadRows(v int64)`

SetReadRows sets ReadRows field to given value.


### GetReadBytes

`func (o *OtelQueryCost) GetReadBytes() int64`

GetReadBytes returns the ReadBytes field if non-nil, zero value otherwise.

### GetReadBytesOk

`func (o *OtelQueryCost) GetReadBytesOk() (*int64, bool)`

GetReadBytesOk returns a tuple with the ReadBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReadBytes

`func (o *OtelQueryCost) SetReadBytes(v int64)`

SetReadBytes sets ReadBytes field to given value.


### GetElapsedNanos

`func (o *OtelQueryCost) GetElapsedNanos() int64`

GetElapsedNanos returns the ElapsedNanos field if non-nil, zero value otherwise.

### GetElapsedNanosOk

`func (o *OtelQueryCost) GetElapsedNanosOk() (*int64, bool)`

GetElapsedNanosOk returns a tuple with the ElapsedNanos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetElapsedNanos

`func (o *OtelQueryCost) SetElapsedNanos(v int64)`

SetElapsedNanos sets ElapsedNanos field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


