# OtelQueryDiagnostic

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | **string** | Where the diagnostic comes from, for example &#x60;syntax&#x60;, &#x60;validation&#x60;, &#x60;capability&#x60;, &#x60;budget&#x60;, &#x60;guard&#x60;, &#x60;value&#x60; or &#x60;result&#x60;. | 
**Code** | **string** | A stable identifier for the diagnostic, for example &#x60;TYPE_MISMATCH&#x60; or &#x60;TRUNCATED&#x60;. | 
**Message** | **string** |  | 
**Location** | Pointer to [**OtelQuerySourceLocation**](OtelQuerySourceLocation.md) |  | [optional] 

## Methods

### NewOtelQueryDiagnostic

`func NewOtelQueryDiagnostic(category string, code string, message string, ) *OtelQueryDiagnostic`

NewOtelQueryDiagnostic instantiates a new OtelQueryDiagnostic object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryDiagnosticWithDefaults

`func NewOtelQueryDiagnosticWithDefaults() *OtelQueryDiagnostic`

NewOtelQueryDiagnosticWithDefaults instantiates a new OtelQueryDiagnostic object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *OtelQueryDiagnostic) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *OtelQueryDiagnostic) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *OtelQueryDiagnostic) SetCategory(v string)`

SetCategory sets Category field to given value.


### GetCode

`func (o *OtelQueryDiagnostic) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *OtelQueryDiagnostic) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *OtelQueryDiagnostic) SetCode(v string)`

SetCode sets Code field to given value.


### GetMessage

`func (o *OtelQueryDiagnostic) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *OtelQueryDiagnostic) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *OtelQueryDiagnostic) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetLocation

`func (o *OtelQueryDiagnostic) GetLocation() OtelQuerySourceLocation`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *OtelQueryDiagnostic) GetLocationOk() (*OtelQuerySourceLocation, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *OtelQueryDiagnostic) SetLocation(v OtelQuerySourceLocation)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *OtelQueryDiagnostic) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


