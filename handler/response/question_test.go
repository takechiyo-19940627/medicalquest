package response

import (
	"encoding/json"
	"testing"

	"github.com/takechiyo-19940627/medicalquest/service/dto"
)

// 入力と同じ件数・同じ順序・同じ内容で変換されることを検証する
func TestNewQuestionResponse(t *testing.T) {
	questions := []dto.QuestionResult{
		{UID: "uid-1", ReferenceCode: "REF-001", Title: "title 1", Content: "content 1"},
		{UID: "uid-2", ReferenceCode: "REF-002", Title: "title 2", Content: "content 2"},
		{UID: "uid-3", ReferenceCode: "REF-003", Title: "title 3", Content: "content 3"},
	}

	got := NewQuestionResponse(questions)

	// 件数が入力と一致すること(先頭に空要素が混入しないこと)
	if len(got.Data) != len(questions) {
		t.Fatalf("len(Data) = %d, want %d", len(got.Data), len(questions))
	}

	for i, q := range questions {
		want := QuestionItem{
			UID:           q.UID,
			ReferenceCode: q.ReferenceCode,
			Title:         q.Title,
			Content:       q.Content,
		}
		if got.Data[i] != want {
			t.Errorf("Data[%d] = %+v, want %+v", i, got.Data[i], want)
		}
	}
}

// 0件(nil / 空スライス)のとき JSON が {"data":[]} になることを検証する
func TestNewQuestionResponse_Empty(t *testing.T) {
	tests := []struct {
		name      string
		questions []dto.QuestionResult
	}{
		{name: "nil", questions: nil},
		{name: "empty slice", questions: []dto.QuestionResult{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewQuestionResponse(tt.questions)

			if got.Data == nil {
				t.Fatal("Data is nil, want empty slice")
			}
			if len(got.Data) != 0 {
				t.Fatalf("len(Data) = %d, want 0", len(got.Data))
			}

			b, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("json.Marshal failed: %v", err)
			}
			if string(b) != `{"data":[]}` {
				t.Errorf("JSON = %s, want %s", b, `{"data":[]}`)
			}
		})
	}
}
