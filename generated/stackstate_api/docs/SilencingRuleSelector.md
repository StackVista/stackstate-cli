# SilencingRuleSelector

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**CheckStateIdentifier** | **string** | The FullCheckStateId string identifying the targeted check state (see SyncedCheckState.identifier). | 

## Methods

### NewSilencingRuleSelector

`func NewSilencingRuleSelector(type_ string, checkStateIdentifier string, ) *SilencingRuleSelector`

NewSilencingRuleSelector instantiates a new SilencingRuleSelector object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSilencingRuleSelectorWithDefaults

`func NewSilencingRuleSelectorWithDefaults() *SilencingRuleSelector`

NewSilencingRuleSelectorWithDefaults instantiates a new SilencingRuleSelector object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *SilencingRuleSelector) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SilencingRuleSelector) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SilencingRuleSelector) SetType(v string)`

SetType sets Type field to given value.


### GetCheckStateIdentifier

`func (o *SilencingRuleSelector) GetCheckStateIdentifier() string`

GetCheckStateIdentifier returns the CheckStateIdentifier field if non-nil, zero value otherwise.

### GetCheckStateIdentifierOk

`func (o *SilencingRuleSelector) GetCheckStateIdentifierOk() (*string, bool)`

GetCheckStateIdentifierOk returns a tuple with the CheckStateIdentifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckStateIdentifier

`func (o *SilencingRuleSelector) SetCheckStateIdentifier(v string)`

SetCheckStateIdentifier sets CheckStateIdentifier field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


