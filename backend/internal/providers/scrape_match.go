package providers

import (
	"strconv"
	"strings"
	"unicode"
)

// PickBestCandidate 根据文件名解析出的片名与年份，从搜索结果中选择最匹配的候选。
// 仅在标题（或原始标题）规范化后完全一致且年份不冲突时返回结果；
// 找不到可靠匹配时返回 nil，避免把“飞驰人生”错配到“飞驰人生3”。
func PickBestCandidate(candidates []ScrapeCandidate, title, year string) *ScrapeCandidate {
	want := normalizeTitle(title)
	if want == "" {
		return nil
	}
	year = strings.TrimSpace(year)
	bestIndex := -1
	bestScore := -1
	bestRating := -1.0
	for i := range candidates {
		candidate := candidates[i]
		matched := normalizeTitle(candidate.Title) == want ||
			(candidate.OriginalTitle != "" && normalizeTitle(candidate.OriginalTitle) == want)
		if !matched {
			continue
		}
		score := 100
		if year != "" {
			candidateYear := strings.TrimSpace(candidate.Year)
			if candidateYear != "" {
				if candidateYear == year {
					score += 40
				} else {
					wantNum, errWant := strconv.Atoi(year)
					gotNum, errGot := strconv.Atoi(candidateYear)
					if errWant != nil || errGot != nil {
						continue
					}
					diff := wantNum - gotNum
					if diff < 0 {
						diff = -diff
					}
					// 允许相差一年（例如首映年份与发行年份不同），相差更大视为不匹配。
					if diff > 1 {
						continue
					}
					score += 10
				}
			}
		}
		if score > bestScore || (score == bestScore && candidate.Rating > bestRating) {
			bestIndex = i
			bestScore = score
			bestRating = candidate.Rating
		}
	}
	if bestIndex < 0 {
		return nil
	}
	return &candidates[bestIndex]
}

func normalizeTitle(value string) string {
	var builder strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}
