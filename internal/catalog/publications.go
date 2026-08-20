package catalog

import "example.com/archive-curation-lab/internal/domain"

func (store *Store) SavePublication(publication domain.Publication) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.publications[publication.ID] = publication
}

func (store *Store) AcceptedRecords(ids []string) []domain.Record {
	store.mu.RLock()
	defer store.mu.RUnlock()
	accepted := make([]domain.Record, 0, len(ids))
	for _, id := range ids {
		record, ok := store.records[id]
		if ok && record.Status == domain.Accepted {
			accepted = append(accepted, record)
		}
	}
	return accepted
}

func (store *Store) MarkPublished(ids []string) {
	store.mu.Lock()
	defer store.mu.Unlock()
	for _, id := range ids {
		record := store.records[id]
		if record.Status == domain.Accepted {
			record.Status = domain.Published
			store.records[id] = record
		}
	}
}

// PublishAccepted 在同一把锁内取出 Accepted 记录副本并原子地标记为 Published。
// 并发发布时，已在本方法中转为 Published 的记录对后续调用不可见，
// 从而保证同一条记录只会被纳入一个发布清单。
func (store *Store) PublishAccepted(ids []string) ([]domain.Record, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()
	accepted := make([]domain.Record, 0, len(ids))
	for _, id := range ids {
		record, ok := store.records[id]
		if !ok || record.Status != domain.Accepted {
			continue
		}
		record.Status = domain.Published
		store.records[id] = record
		accepted = append(accepted, record)
	}
	return accepted, len(accepted) > 0
}
