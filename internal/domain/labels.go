package domain

import "strings"

type Label struct {
	Key   string
	Value string
}
type Labels []Label

func (labels Labels) Set(key, value string) Labels {
	key, value = strings.TrimSpace(key), strings.TrimSpace(value)
	for index := range labels {
		if labels[index].Key == key {
			labels[index].Value = value
			return labels
		}
	}
	return append(labels, Label{Key: key, Value: value})
}

func (labels Labels) Get(key string) (string, bool) {
	for _, label := range labels {
		if label.Key == key {
			return label.Value, true
		}
	}
	return "", false
}
func (labels Labels) Has(key string) bool { _, ok := labels.Get(key); return ok }
func (labels Labels) Keys() []string {
	result := make([]string, 0, len(labels))
	for _, label := range labels {
		result = append(result, label.Key)
	}
	return result
}
func (labels Labels) Values() []string {
	result := make([]string, 0, len(labels))
	for _, label := range labels {
		result = append(result, label.Value)
	}
	return result
}
func (labels Labels) Merge(other Labels) Labels {
	result := append(Labels(nil), labels...)
	for _, label := range other {
		result = result.Set(label.Key, label.Value)
	}
	return result
}
func (labels Labels) Empty() bool {
	for _, label := range labels {
		if strings.TrimSpace(label.Key) != "" && strings.TrimSpace(label.Value) != "" {
			return false
		}
	}
	return true
}
func (labels Labels) Clean() Labels {
	result := make(Labels, 0, len(labels))
	for _, label := range labels {
		key, value := strings.TrimSpace(label.Key), strings.TrimSpace(label.Value)
		if key != "" && value != "" {
			result = result.Set(key, value)
		}
	}
	return result
}
