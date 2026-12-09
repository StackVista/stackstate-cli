# CreateSilencingRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StartTimeEpochMs** | Pointer to **int64** |  | [optional] 
**EndTimeEpochMs** | Pointer to **int64** |  | [optional] 
**Note** | **string** | Human-readable reason for the silencing rule. | 
**Selector** | [**SilencingRuleSelector**](SilencingRuleSelector.md) |  | 

## Methods

### NewCreateSilencingRule

`func NewCreateSilencingRule(note string, selector SilencingRuleSelector, ) *CreateSilencingRule`

NewCreateSilencingRule instantiates a new CreateSilencingRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateSilencingRuleWithDefaults

`func NewCreateSilencingRuleWithDefaults() *CreateSilencingRule`

NewCreateSilencingRuleWithDefaults instantiates a new CreateSilencingRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStartTimeEpochMs

`func (o *CreateSilencingRule) GetStartTimeEpochMs() int64`

GetStartTimeEpochMs returns the StartTimeEpochMs field if non-nil, zero value otherwise.

### GetStartTimeEpochMsOk

`func (o *CreateSilencingRule) GetStartTimeEpochMsOk() (*int64, bool)`

GetStartTimeEpochMsOk returns a tuple with the StartTimeEpochMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTimeEpochMs

`func (o *CreateSilencingRule) SetStartTimeEpochMs(v int64)`

SetStartTimeEpochMs sets StartTimeEpochMs field to given value.

### HasStartTimeEpochMs

`func (o *CreateSilencingRule) HasStartTimeEpochMs() bool`

HasStartTimeEpochMs returns a boolean if a field has been set.

### GetEndTimeEpochMs

`func (o *CreateSilencingRule) GetEndTimeEpochMs() int64`

GetEndTimeEpochMs returns the EndTimeEpochMs field if non-nil, zero value otherwise.

### GetEndTimeEpochMsOk

`func (o *CreateSilencingRule) GetEndTimeEpochMsOk() (*int64, bool)`

GetEndTimeEpochMsOk returns a tuple with the EndTimeEpochMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTimeEpochMs

`func (o *CreateSilencingRule) SetEndTimeEpochMs(v int64)`

SetEndTimeEpochMs sets EndTimeEpochMs field to given value.

### HasEndTimeEpochMs

`func (o *CreateSilencingRule) HasEndTimeEpochMs() bool`

HasEndTimeEpochMs returns a boolean if a field has been set.

### GetNote

`func (o *CreateSilencingRule) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *CreateSilencingRule) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *CreateSilencingRule) SetNote(v string)`

SetNote sets Note field to given value.


### GetSelector

`func (o *CreateSilencingRule) GetSelector() SilencingRuleSelector`

GetSelector returns the Selector field if non-nil, zero value otherwise.

### GetSelectorOk

`func (o *CreateSilencingRule) GetSelectorOk() (*SilencingRuleSelector, bool)`

GetSelectorOk returns a tuple with the Selector field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelector

`func (o *CreateSilencingRule) SetSelector(v SilencingRuleSelector)`

SetSelector sets Selector field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


