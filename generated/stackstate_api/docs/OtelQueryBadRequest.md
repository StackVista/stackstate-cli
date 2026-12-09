# OtelQueryBadRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Message** | **string** |  | 
**Diagnostic** | [**OtelQueryDiagnostic**](OtelQueryDiagnostic.md) |  | 

## Methods

### NewOtelQueryBadRequest

`func NewOtelQueryBadRequest(type_ string, message string, diagnostic OtelQueryDiagnostic, ) *OtelQueryBadRequest`

NewOtelQueryBadRequest instantiates a new OtelQueryBadRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryBadRequestWithDefaults

`func NewOtelQueryBadRequestWithDefaults() *OtelQueryBadRequest`

NewOtelQueryBadRequestWithDefaults instantiates a new OtelQueryBadRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *OtelQueryBadRequest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OtelQueryBadRequest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OtelQueryBadRequest) SetType(v string)`

SetType sets Type field to given value.


### GetMessage

`func (o *OtelQueryBadRequest) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *OtelQueryBadRequest) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *OtelQueryBadRequest) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetDiagnostic

`func (o *OtelQueryBadRequest) GetDiagnostic() OtelQueryDiagnostic`

GetDiagnostic returns the Diagnostic field if non-nil, zero value otherwise.

### GetDiagnosticOk

`func (o *OtelQueryBadRequest) GetDiagnosticOk() (*OtelQueryDiagnostic, bool)`

GetDiagnosticOk returns a tuple with the Diagnostic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiagnostic

`func (o *OtelQueryBadRequest) SetDiagnostic(v OtelQueryDiagnostic)`

SetDiagnostic sets Diagnostic field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


