# SilencingState

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**SinceTimestamp** | **int64** | Start of the silencing that muted the element. | 

## Methods

### NewSilencingState

`func NewSilencingState(type_ string, sinceTimestamp int64, ) *SilencingState`

NewSilencingState instantiates a new SilencingState object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSilencingStateWithDefaults

`func NewSilencingStateWithDefaults() *SilencingState`

NewSilencingStateWithDefaults instantiates a new SilencingState object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *SilencingState) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SilencingState) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SilencingState) SetType(v string)`

SetType sets Type field to given value.


### GetSinceTimestamp

`func (o *SilencingState) GetSinceTimestamp() int64`

GetSinceTimestamp returns the SinceTimestamp field if non-nil, zero value otherwise.

### GetSinceTimestampOk

`func (o *SilencingState) GetSinceTimestampOk() (*int64, bool)`

GetSinceTimestampOk returns a tuple with the SinceTimestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSinceTimestamp

`func (o *SilencingState) SetSinceTimestamp(v int64)`

SetSinceTimestamp sets SinceTimestamp field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


