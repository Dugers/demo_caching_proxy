package cache

import "fmt"

func (s *Service) buildKey(URL string, method string) string {
	return fmt.Sprintf("%s_%s", method, URL)
}
