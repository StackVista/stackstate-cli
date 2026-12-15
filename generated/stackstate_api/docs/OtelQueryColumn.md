# OtelQueryColumn

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** |  | 
**ValueType** | [**OtelValueType**](OtelValueType.md) |  | 
**Unit** | Pointer to **string** | Declared unit of the numeric values. Values retain this unit without implicit rescaling. | [optional] 

## Methods

### NewOtelQueryColumn

`func NewOtelQueryColumn(name string, valueType OtelValueType, ) *OtelQueryColumn`

NewOtelQueryColumn instantiates a new OtelQueryColumn object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryColumnWithDefaults

`func NewOtelQueryColumnWithDefaults() *OtelQueryColumn`

NewOtelQueryColumnWithDefaults instantiates a new OtelQueryColumn object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *OtelQueryColumn) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OtelQueryColumn) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OtelQueryColumn) SetName(v string)`

SetName sets Name field to given value.


### GetValueType

`func (o *OtelQueryColumn) GetValueType() OtelValueType`

GetValueType returns the ValueType field if non-nil, zero value otherwise.

### GetValueTypeOk

`func (o *OtelQueryColumn) GetValueTypeOk() (*OtelValueType, bool)`

GetValueTypeOk returns a tuple with the ValueType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValueType

`func (o *OtelQueryColumn) SetValueType(v OtelValueType)`

SetValueType sets ValueType field to given value.


### GetUnit

`func (o *OtelQueryColumn) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *OtelQueryColumn) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *OtelQueryColumn) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *OtelQueryColumn) HasUnit() bool`

HasUnit returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


