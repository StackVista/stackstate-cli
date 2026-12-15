# SilencingRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Identifier** | **string** | Unique URN for this silencing rule. | 
**Note** | **string** |  | 
**StartTimeEpochMs** | **int64** |  | 
**EndTimeEpochMs** | **int64** |  | 
**Selector** | [**SilencingRuleSelector**](SilencingRuleSelector.md) |  | 

## Methods

### NewSilencingRule

`func NewSilencingRule(identifier string, note string, startTimeEpochMs int64, endTimeEpochMs int64, selector SilencingRuleSelector, ) *SilencingRule`

NewSilencingRule instantiates a new SilencingRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSilencingRuleWithDefaults

`func NewSilencingRuleWithDefaults() *SilencingRule`

NewSilencingRuleWithDefaults instantiates a new SilencingRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIdentifier

`func (o *SilencingRule) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *SilencingRule) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *SilencingRule) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.


### GetNote

`func (o *SilencingRule) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *SilencingRule) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *SilencingRule) SetNote(v string)`

SetNote sets Note field to given value.


### GetStartTimeEpochMs

`func (o *SilencingRule) GetStartTimeEpochMs() int64`

GetStartTimeEpochMs returns the StartTimeEpochMs field if non-nil, zero value otherwise.

### GetStartTimeEpochMsOk

`func (o *SilencingRule) GetStartTimeEpochMsOk() (*int64, bool)`

GetStartTimeEpochMsOk returns a tuple with the StartTimeEpochMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTimeEpochMs

`func (o *SilencingRule) SetStartTimeEpochMs(v int64)`

SetStartTimeEpochMs sets StartTimeEpochMs field to given value.


### GetEndTimeEpochMs

`func (o *SilencingRule) GetEndTimeEpochMs() int64`

GetEndTimeEpochMs returns the EndTimeEpochMs field if non-nil, zero value otherwise.

### GetEndTimeEpochMsOk

`func (o *SilencingRule) GetEndTimeEpochMsOk() (*int64, bool)`

GetEndTimeEpochMsOk returns a tuple with the EndTimeEpochMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTimeEpochMs

`func (o *SilencingRule) SetEndTimeEpochMs(v int64)`

SetEndTimeEpochMs sets EndTimeEpochMs field to given value.


### GetSelector

`func (o *SilencingRule) GetSelector() SilencingRuleSelector`

GetSelector returns the Selector field if non-nil, zero value otherwise.

### GetSelectorOk

`func (o *SilencingRule) GetSelectorOk() (*SilencingRuleSelector, bool)`

GetSelectorOk returns a tuple with the Selector field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelector

`func (o *SilencingRule) SetSelector(v SilencingRuleSelector)`

SetSelector sets Selector field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


