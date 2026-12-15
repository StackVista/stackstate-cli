# OtelQueryOptions

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TypeMismatchCounts** | Pointer to **bool** | Adds counts of values with incompatible types for each comparison. For example, comparing &#x60;latency_ms &gt; 100&#x60; counts string values such as &#x60;\&quot;150\&quot;&#x60; as type mismatches. Results are unchanged; the additional reads count toward the request budget. | [optional] [default to false]
**IncludePredicateWitnesses** | Pointer to **bool** | Adds structured correlation_witness_&lt;clauseId&gt; columns to log Records for each related_span clause occurrence. Each value contains clauseId, records, and truncated, encoded as OTLP JSON in an OtelStructuredValue string. Only returned log rows are enriched. Span reads apply the caller&#39;s get-traces scope and retained storage, independently of the log interval. Server per-row/per-clause count and added response-byte limits apply. The byte limit includes structured API values, column metadata, and separators, including JSON escaping; existing log values and the response envelope are excluded. Display limits do not change predicate truth. Inactive clauses and true negations return no display records. Witness reads share the query budget; failures remain errors. Table and series results are rejected. | [optional] [default to false]
**ResolveLinkedSpans** | Pointer to **bool** | Adds a structured linked_span column to log Records, using exact trace and span IDs from returned rows. Reads apply the caller&#39;s get-traces scope and retained span storage, independently of the log interval. The server byte limit counts the UTF-8 JSON bytes added by structured API values, column metadata, and array separators, including JSON string escaping; existing log values and the response envelope are excluded. Time limits reserve time to return completed logs; cancellation cleanup can finish in the background. Limits do not change log selection. Explicit related_span predicates still enforce their own limits and errors. | [optional] [default to false]

## Methods

### NewOtelQueryOptions

`func NewOtelQueryOptions() *OtelQueryOptions`

NewOtelQueryOptions instantiates a new OtelQueryOptions object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOtelQueryOptionsWithDefaults

`func NewOtelQueryOptionsWithDefaults() *OtelQueryOptions`

NewOtelQueryOptionsWithDefaults instantiates a new OtelQueryOptions object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTypeMismatchCounts

`func (o *OtelQueryOptions) GetTypeMismatchCounts() bool`

GetTypeMismatchCounts returns the TypeMismatchCounts field if non-nil, zero value otherwise.

### GetTypeMismatchCountsOk

`func (o *OtelQueryOptions) GetTypeMismatchCountsOk() (*bool, bool)`

GetTypeMismatchCountsOk returns a tuple with the TypeMismatchCounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTypeMismatchCounts

`func (o *OtelQueryOptions) SetTypeMismatchCounts(v bool)`

SetTypeMismatchCounts sets TypeMismatchCounts field to given value.

### HasTypeMismatchCounts

`func (o *OtelQueryOptions) HasTypeMismatchCounts() bool`

HasTypeMismatchCounts returns a boolean if a field has been set.

### GetIncludePredicateWitnesses

`func (o *OtelQueryOptions) GetIncludePredicateWitnesses() bool`

GetIncludePredicateWitnesses returns the IncludePredicateWitnesses field if non-nil, zero value otherwise.

### GetIncludePredicateWitnessesOk

`func (o *OtelQueryOptions) GetIncludePredicateWitnessesOk() (*bool, bool)`

GetIncludePredicateWitnessesOk returns a tuple with the IncludePredicateWitnesses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludePredicateWitnesses

`func (o *OtelQueryOptions) SetIncludePredicateWitnesses(v bool)`

SetIncludePredicateWitnesses sets IncludePredicateWitnesses field to given value.

### HasIncludePredicateWitnesses

`func (o *OtelQueryOptions) HasIncludePredicateWitnesses() bool`

HasIncludePredicateWitnesses returns a boolean if a field has been set.

### GetResolveLinkedSpans

`func (o *OtelQueryOptions) GetResolveLinkedSpans() bool`

GetResolveLinkedSpans returns the ResolveLinkedSpans field if non-nil, zero value otherwise.

### GetResolveLinkedSpansOk

`func (o *OtelQueryOptions) GetResolveLinkedSpansOk() (*bool, bool)`

GetResolveLinkedSpansOk returns a tuple with the ResolveLinkedSpans field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResolveLinkedSpans

`func (o *OtelQueryOptions) SetResolveLinkedSpans(v bool)`

SetResolveLinkedSpans sets ResolveLinkedSpans field to given value.

### HasResolveLinkedSpans

`func (o *OtelQueryOptions) HasResolveLinkedSpans() bool`

HasResolveLinkedSpans returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


