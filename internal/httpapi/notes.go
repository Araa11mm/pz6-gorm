package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"example.com/pz6-gorm/internal/models"
)

type createNoteReq struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	UserID  uint     `json:"userId"`
	Tags    []string `json:"tags"`
}

func (h *Handlers) CreateNote(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var in createNoteReq
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}

	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || in.UserID == 0 {
		writeErr(w, http.StatusBadRequest, "title and userId are required")
		return
	}

	if len([]rune(in.Title)) > 200 {
		writeErr(w, http.StatusBadRequest, "title is too long")
		return
	}

	names := make([]string, 0)
	seen := make(map[string]bool)

	for _, name := range in.Tags {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		if len([]rune(name)) > 50 {
			writeErr(w, http.StatusBadRequest, "tag name is too long")
			return
		}
		seen[name] = true
		names = append(names, name)
	}

	var note models.Note

	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.First(&user, in.UserID).Error; err != nil {
			return err
		}

		tags := make([]models.Tag, 0, len(names))

		for _, name := range names {
			candidate := models.Tag{Name: name}

			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "name"}},
				DoNothing: true,
			}).Create(&candidate).Error; err != nil {
				return err
			}

			var tag models.Tag
			if err := tx.Where("name = ?", name).First(&tag).Error; err != nil {
				return err
			}
			tags = append(tags, tag)
		}

		note = models.Note{
			Title:   in.Title,
			Content: in.Content,
			UserID:  in.UserID,
			Tags:    tags,
		}

		if err := tx.Create(&note).Error; err != nil {
			return err
		}

		return tx.Preload("User").
			Preload("Tags").
			First(&note, note.ID).Error
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeErr(w, http.StatusNotFound, "user not found")
			return
		}

		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, note)
}
