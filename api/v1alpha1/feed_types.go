package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// FeedSpec defines the desired state of Feed.
type FeedSpec struct {
	// URL is the feed URL to fetch (identity from normalized form).
	// +kubebuilder:validation:MinLength=1
	URL string `json:"url"`
	// IntervalSeconds is ignored by the operator. It remains so existing manifests
	// still apply. Minimum 60.
	// +kubebuilder:validation:Minimum=60
	IntervalSeconds *int32 `json:"intervalSeconds,omitempty"`
}

// FeedStatus defines the observed state of Feed.
type FeedStatus struct {
	NormalizedURL           string       `json:"normalizedURL,omitempty"`
	ObservedGeneration      int64        `json:"observedGeneration,omitempty"`
	LastFetchTime           *metav1.Time `json:"lastFetchTime,omitempty"`
	LastSuccessTime         *metav1.Time `json:"lastSuccessTime,omitempty"`
	ItemCount               int64        `json:"itemCount,omitempty"`
	ErrorCount              int64        `json:"errorCount,omitempty"`
	ETag                    string       `json:"etag,omitempty"`
	LastModified            string       `json:"lastModified,omitempty"`
	ConsecutiveFails        int32        `json:"consecutiveFails,omitempty"`
	ConsecutiveNotFound     int32        `json:"consecutiveNotFound,omitempty"`
	QuietStreak             int32        `json:"quietStreak,omitempty"`
	DocumentIntervalSeconds int64        `json:"documentIntervalSeconds,omitempty"`
	CacheIntervalSeconds    int64        `json:"cacheIntervalSeconds,omitempty"`
	ServerWaitSeconds       int64        `json:"serverWaitSeconds,omitempty"`
	// SkipHours bit h is UTC hour h. SkipDays bit 0 is Monday through bit 6 Sunday.
	SkipHours     int32        `json:"skipHours,omitempty"`
	SkipDays      int32        `json:"skipDays,omitempty"`
	NextCheckTime *metav1.Time `json:"nextCheckTime,omitempty"`
	// Schedule is the gap from the last check to the next one, such as 15m47s.
	Schedule string `json:"schedule,omitempty"`
	// ScheduleComment is the one-sentence reason for that gap.
	ScheduleComment string             `json:"scheduleComment,omitempty"`
	ScheduleReason  string             `json:"scheduleReason,omitempty"`
	Conditions      []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=feed
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Items",type=integer,JSONPath=`.status.itemCount`
// +kubebuilder:printcolumn:name="Errors",type=integer,JSONPath=`.status.errorCount`
// +kubebuilder:printcolumn:name="LastFetch",type=date,JSONPath=`.status.lastFetchTime`
// +kubebuilder:printcolumn:name="Next",type=string,JSONPath=`.status.nextCheckTime`
// +kubebuilder:printcolumn:name="Schedule",type=string,JSONPath=`.status.schedule`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// Feed is the Schema for the feeds API.
type Feed struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              FeedSpec   `json:"spec,omitempty"`
	Status            FeedStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// FeedList contains a list of Feed.
type FeedList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Feed `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Feed{}, &FeedList{})
}
