# OtelQueryRecords

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Columns** | [**[]OtelQueryColumn**](OtelQueryColumn.md) |  | 
**Rows** | [**[][]OtelValue**]([]OtelValue.md) | Each row has one value per column, in column order. | 

## Methods

### NewOtelQueryRecords

`func NewOtelQueryRecords(type_ string, columns []OtelQueryColumn, rows [][]OtelValue, ) *OtelQueryRecords`

NewOtelQueryRecords instantiates a new OtelQueryRecords object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryRecordsWithDefaults

`func NewOtelQueryRecordsWithDefaults() *OtelQueryRecords`

NewOtelQueryRecordsWithDefaults instantiates a new OtelQueryRecords object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *OtelQueryRecords) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OtelQueryRecords) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OtelQueryRecords) SetType(v string)`

SetType sets Type field to given value.


### GetColumns

`func (o *OtelQueryRecords) GetColumns() []OtelQueryColumn`

GetColumns returns the Columns field if non-nil, zero value otherwise.

### GetColumnsOk

`func (o *OtelQueryRecords) GetColumnsOk() (*[]OtelQueryColumn, bool)`

GetColumnsOk returns a tuple with the Columns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColumns

`func (o *OtelQueryRecords) SetColumns(v []OtelQueryColumn)`

SetColumns sets Columns field to given value.


### GetRows

`func (o *OtelQueryRecords) GetRows() [][]OtelValue`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *OtelQueryRecords) GetRowsOk() (*[][]OtelValue, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *OtelQueryRecords) SetRows(v [][]OtelValue)`

SetRows sets Rows field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


