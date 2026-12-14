# OtelQueryInvalidQuery

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Diagnostic** | [**OtelQueryDiagnostic**](OtelQueryDiagnostic.md) |  | 

## Methods

### NewOtelQueryInvalidQuery

`func NewOtelQueryInvalidQuery(type_ string, diagnostic OtelQueryDiagnostic, ) *OtelQueryInvalidQuery`

NewOtelQueryInvalidQuery instantiates a new OtelQueryInvalidQuery object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryInvalidQueryWithDefaults

`func NewOtelQueryInvalidQueryWithDefaults() *OtelQueryInvalidQuery`

NewOtelQueryInvalidQueryWithDefaults instantiates a new OtelQueryInvalidQuery object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *OtelQueryInvalidQuery) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OtelQueryInvalidQuery) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OtelQueryInvalidQuery) SetType(v string)`

SetType sets Type field to given value.


### GetDiagnostic

`func (o *OtelQueryInvalidQuery) GetDiagnostic() OtelQueryDiagnostic`

GetDiagnostic returns the Diagnostic field if non-nil, zero value otherwise.

### GetDiagnosticOk

`func (o *OtelQueryInvalidQuery) GetDiagnosticOk() (*OtelQueryDiagnostic, bool)`

GetDiagnosticOk returns a tuple with the Diagnostic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiagnostic

`func (o *OtelQueryInvalidQuery) SetDiagnostic(v OtelQueryDiagnostic)`

SetDiagnostic sets Diagnostic field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


