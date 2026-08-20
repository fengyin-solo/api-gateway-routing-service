package service

import (
	"sort"
	"time"

	"apigw/internal/model"
)

// GetAccessLog 查询单条访问日志。
func (s *Service) GetAccessLog(id string) (*model.AccessLog, error) {
	return s.store.GetAccessLog(id)
}

// ListAccessLogs 分页筛选查询访问日志，按时间倒序。
func (s *Service) ListAccessLogs(filter model.AccessLogFilter, page, size int) ([]*model.AccessLog, int, error) {
	all := s.store.ListAccessLogs()
	matched := make([]*model.AccessLog, 0, len(all))
	for _, l := range all {
		if filter.Match(l) {
			matched = append(matched, l)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.AccessLog{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// DeleteAccessLog 删除访问日志。
func (s *Service) DeleteAccessLog(id string) error {
	return s.store.DeleteAccessLog(id)
}

// CleanupResult 日志清理结果。
type CleanupResult struct {
	Deleted int `json:"deleted"`
}

// CleanupAccessLogs 清理指定时间之前的访问日志，返回删除条数。
func (s *Service) CleanupAccessLogs(before time.Time) (*CleanupResult, error) {
	res := &CleanupResult{}
	for _, l := range s.store.ListAccessLogs() {
		if l.CreatedAt.Before(before) {
			if err := s.store.DeleteAccessLog(l.ID); err == nil {
				res.Deleted++
			}
		}
	}
	return res, nil
}
