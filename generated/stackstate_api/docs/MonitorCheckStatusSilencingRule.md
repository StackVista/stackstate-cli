# MonitorCheckStatusSilencingRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  | 
**Identifier** | **string** | The unique identifier (URN) of the silencing rule. | 
**Note** | **string** | Human-readable reason for the external silencing. | 
**StartTimeEpochMs** | **int64** |  | 
**EndTimeEpochMs** | **int64** |  | 
**Active** | **bool** | False when the rule no longer exists, and the check state is only still silenced by it until the next health sync. Such a rule cannot be removed to unmute the check state. | 

## Methods

### NewMonitorCheckStatusSilencingRule

`func NewMonitorCheckStatusSilencingRule(type_ string, identifier string, note string, startTimeEpochMs int64, endTimeEpochMs int64, active bool, ) *MonitorCheckStatusSilencingRule`

NewMonitorCheckStatusSilencingRule instantiates a new MonitorCheckStatusSilencingRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorCheckStatusSilencingRuleWithDefaults

`func NewMonitorCheckStatusSilencingRuleWithDefaults() *MonitorCheckStatusSilencingRule`

NewMonitorCheckStatusSilencingRuleWithDefaults instantiates a new MonitorCheckStatusSilencingRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *MonitorCheckStatusSilencingRule) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *MonitorCheckStatusSilencingRule) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *MonitorCheckStatusSilencingRule) SetType(v string)`

SetType sets Type field to given value.


### GetIdentifier

`func (o *MonitorCheckStatusSilencingRule) GetIdentifier() string`

GetIdentifier returns the Identifier field if non-nil, zero value otherwise.

### GetIdentifierOk

`func (o *MonitorCheckStatusSilencingRule) GetIdentifierOk() (*string, bool)`

GetIdentifierOk returns a tuple with the Identifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifier

`func (o *MonitorCheckStatusSilencingRule) SetIdentifier(v string)`

SetIdentifier sets Identifier field to given value.


### GetNote

`func (o *MonitorCheckStatusSilencingRule) GetNote() string`

GetNote returns the Note field if non-nil, zero value otherwise.

### GetNoteOk

`func (o *MonitorCheckStatusSilencingRule) GetNoteOk() (*string, bool)`

GetNoteOk returns a tuple with the Note field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNote

`func (o *MonitorCheckStatusSilencingRule) SetNote(v string)`

SetNote sets Note field to given value.


### GetStartTimeEpochMs

`func (o *MonitorCheckStatusSilencingRule) GetStartTimeEpochMs() int64`

GetStartTimeEpochMs returns the StartTimeEpochMs field if non-nil, zero value otherwise.

### GetStartTimeEpochMsOk

`func (o *MonitorCheckStatusSilencingRule) GetStartTimeEpochMsOk() (*int64, bool)`

GetStartTimeEpochMsOk returns a tuple with the StartTimeEpochMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTimeEpochMs

`func (o *MonitorCheckStatusSilencingRule) SetStartTimeEpochMs(v int64)`

SetStartTimeEpochMs sets StartTimeEpochMs field to given value.


### GetEndTimeEpochMs

`func (o *MonitorCheckStatusSilencingRule) GetEndTimeEpochMs() int64`

GetEndTimeEpochMs returns the EndTimeEpochMs field if non-nil, zero value otherwise.

### GetEndTimeEpochMsOk

`func (o *MonitorCheckStatusSilencingRule) GetEndTimeEpochMsOk() (*int64, bool)`

GetEndTimeEpochMsOk returns a tuple with the EndTimeEpochMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTimeEpochMs

`func (o *MonitorCheckStatusSilencingRule) SetEndTimeEpochMs(v int64)`

SetEndTimeEpochMs sets EndTimeEpochMs field to given value.


### GetActive

`func (o *MonitorCheckStatusSilencingRule) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *MonitorCheckStatusSilencingRule) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *MonitorCheckStatusSilencingRule) SetActive(v bool)`

SetActive sets Active field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


