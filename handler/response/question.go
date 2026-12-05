package response

import (
	"github.com/takechiyo-19940627/medicalquest/service/dto"
)

type QuestionsResponse struct {
	Data []QuestionItem `json:"data"`
}

type QuestionItem struct {
	UID           string `json:"uid"`
	ReferenceCode string `json:"reference_code"`
	Title         string `json:"title"`
	Content       string `json:"content"`
}

// NewQuestionResponse は問題一覧のレスポンスを生成する
// 0件の場合も JSON が {"data": []} となるよう、空スライス(非 nil)を返す
func NewQuestionResponse(questions []dto.QuestionResult) QuestionsResponse {
	items := make([]QuestionItem, 0, len(questions))

	for _, q := range questions {
		items = append(items, QuestionItem{
			UID:           q.UID,
			ReferenceCode: q.ReferenceCode,
			Title:         q.Title,
			Content:       q.Content,
		})
	}

	return QuestionsResponse{
		Data: items,
	}
}

type AnswerResponse struct {
	Data AnswerItem `json:"data"`
}

type AnswerItem struct {
	IsCorrect bool `json:"is_correct"`
}

func NewAnswerResponse(result dto.AnswerResult) AnswerResponse {
	return AnswerResponse{
		Data: AnswerItem{
			IsCorrect: result.IsCorrect,
		},
	}
}
