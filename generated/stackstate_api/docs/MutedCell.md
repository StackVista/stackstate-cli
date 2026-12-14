# MutedCell

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Silencing** | Pointer to [**SilencingState**](SilencingState.md) |  | [optional] 

## Methods

### NewMutedCell

`func NewMutedCell(type_ string, ) *MutedCell`

NewMutedCell instantiates a new MutedCell object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMutedCellWithDefaults

`func NewMutedCellWithDefaults() *MutedCell`

NewMutedCellWithDefaults instantiates a new MutedCell object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *MutedCell) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MutedCell) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MutedCell) SetType(v string)`

SetType sets Type field to given value.


### GetSilencing

`func (o *MutedCell) GetSilencing() SilencingState`

GetSilencing returns the Silencing field if non-nil, zero value otherwise.

### GetSilencingOk

`func (o *MutedCell) GetSilencingOk() (*SilencingState, bool)`

GetSilencingOk returns a tuple with the Silencing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSilencing

`func (o *MutedCell) SetSilencing(v SilencingState)`

SetSilencing sets Silencing field to given value.

### HasSilencing

`func (o *MutedCell) HasSilencing() bool`

HasSilencing returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


