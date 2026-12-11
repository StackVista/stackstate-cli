# SilencingRuleConflictError

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Message** | **string** |  | 
**ExistingIdentifier** | **string** | The identifier of the already-active silencing rule. | 

## Methods

### NewSilencingRuleConflictError

`func NewSilencingRuleConflictError(message string, existingIdentifier string, ) *SilencingRuleConflictError`

NewSilencingRuleConflictError instantiates a new SilencingRuleConflictError object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSilencingRuleConflictErrorWithDefaults

`func NewSilencingRuleConflictErrorWithDefaults() *SilencingRuleConflictError`

NewSilencingRuleConflictErrorWithDefaults instantiates a new SilencingRuleConflictError object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMessage

`func (o *SilencingRuleConflictError) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SilencingRuleConflictError) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SilencingRuleConflictError) SetMessage(v string)`

SetMessage sets Message field to given value.


### GetExistingIdentifier

`func (o *SilencingRuleConflictError) GetExistingIdentifier() string`

GetExistingIdentifier returns the ExistingIdentifier field if non-nil, zero value otherwise.

### GetExistingIdentifierOk

`func (o *SilencingRuleConflictError) GetExistingIdentifierOk() (*string, bool)`

GetExistingIdentifierOk returns a tuple with the ExistingIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExistingIdentifier

`func (o *SilencingRuleConflictError) SetExistingIdentifier(v string)`

SetExistingIdentifier sets ExistingIdentifier field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


