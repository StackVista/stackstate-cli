# PieChart

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Unit** | Pointer to **string** |  | [optional] 
**Decimals** | Pointer to **int32** |  | [optional] 
**Calculation** | Pointer to [**ChartCalculation**](ChartCalculation.md) |  | [optional] 
**Sort** | Pointer to **string** |  | [optional] 
**DisplayType** | Pointer to **string** | Display as a pie or donut chart. Defaults to pie when omitted. | [optional] 

## Methods

### NewPieChart

`func NewPieChart(type_ string, ) *PieChart`

NewPieChart instantiates a new PieChart object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPieChartWithDefaults

`func NewPieChartWithDefaults() *PieChart`

NewPieChartWithDefaults instantiates a new PieChart object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *PieChart) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PieChart) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PieChart) SetType(v string)`

SetType sets Type field to given value.


### GetUnit

`func (o *PieChart) GetUnit() string`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *PieChart) GetUnitOk() (*string, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *PieChart) SetUnit(v string)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *PieChart) HasUnit() bool`

HasUnit returns a boolean if a field has been set.

### GetDecimals

`func (o *PieChart) GetDecimals() int32`

GetDecimals returns the Decimals field if non-nil, zero value otherwise.

### GetDecimalsOk

`func (o *PieChart) GetDecimalsOk() (*int32, bool)`

GetDecimalsOk returns a tuple with the Decimals field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDecimals

`func (o *PieChart) SetDecimals(v int32)`

SetDecimals sets Decimals field to given value.

### HasDecimals

`func (o *PieChart) HasDecimals() bool`

HasDecimals returns a boolean if a field has been set.

### GetCalculation

`func (o *PieChart) GetCalculation() ChartCalculation`

GetCalculation returns the Calculation field if non-nil, zero value otherwise.

### GetCalculationOk

`func (o *PieChart) GetCalculationOk() (*ChartCalculation, bool)`

GetCalculationOk returns a tuple with the Calculation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCalculation

`func (o *PieChart) SetCalculation(v ChartCalculation)`

SetCalculation sets Calculation field to given value.

### HasCalculation

`func (o *PieChart) HasCalculation() bool`

HasCalculation returns a boolean if a field has been set.

### GetSort

`func (o *PieChart) GetSort() string`

GetSort returns the Sort field if non-nil, zero value otherwise.

### GetSortOk

`func (o *PieChart) GetSortOk() (*string, bool)`

GetSortOk returns a tuple with the Sort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSort

`func (o *PieChart) SetSort(v string)`

SetSort sets Sort field to given value.

### HasSort

`func (o *PieChart) HasSort() bool`

HasSort returns a boolean if a field has been set.

### GetDisplayType

`func (o *PieChart) GetDisplayType() string`

GetDisplayType returns the DisplayType field if non-nil, zero value otherwise.

### GetDisplayTypeOk

`func (o *PieChart) GetDisplayTypeOk() (*string, bool)`

GetDisplayTypeOk returns a tuple with the DisplayType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayType

`func (o *PieChart) SetDisplayType(v string)`

SetDisplayType sets DisplayType field to given value.

### HasDisplayType

`func (o *PieChart) HasDisplayType() bool`

HasDisplayType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


