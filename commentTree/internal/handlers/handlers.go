package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	customerrors "github.com/Egor-Pomidor-pdf/CommentTree/commentTree/internal/custom-errors"
	"github.com/Egor-Pomidor-pdf/CommentTree/commentTree/internal/service"
	"github.com/wb-go/wbf/ginext"
)

type commentHandler struct {
	service service.CommentService
}

func NewHandler(srv service.CommentService) *commentHandler {
	return &commentHandler{service: srv}
}

// toDo: add in DTO
type reqToCreate struct {
	UserID   int64  `json:"user_id"`
	ParentID *int64 `json:"parent_id"`
	Content  string `json:"content"`
}

func (h *commentHandler) CreateComment(c *ginext.Context) {
	var body reqToCreate
	err := c.BindJSON(&body)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, ginext.H{"error": fmt.Sprintf("invalid body (parsing): %s", err.Error())})
		return
	}

	comment, err := h.service.CreateComment(c, body.UserID, body.ParentID, body.Content)
	if err != nil {
		switch {
		case errors.Is(err, customerrors.ErrCommentEmpty),
			errors.Is(err, customerrors.ErrCommentTooLong):
			c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		case errors.Is(err, customerrors.ErrNotFound):
			c.JSON(http.StatusNotFound, ginext.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, ginext.H{"error": "internal server error (default)"})
		}
		return
	}
	c.JSON(http.StatusCreated, comment)
}

func (h *commentHandler) GetComments(c *ginext.Context) {
	parentIDStr := c.Query("parent")
	var parentID *int64
	if parentIDStr != "" {
		id, err := strconv.ParseInt(parentIDStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, ginext.H{"error": "неверный id родителя"})
			return
		}
		parentID = &id
	}

	page, err := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	limit, err := strconv.ParseInt(c.DefaultQuery("limit", "10"), 10, 64)
	sort := c.DefaultQuery("sort", "asc")

	comments, err := h.service.GetCommentTree(c, parentID, page, limit, sort)
	if err != nil {
		switch {
		case errors.Is(err, customerrors.ErrNotFound):
			c.JSON(http.StatusNotFound, ginext.H{"error": err.Error()})
		case errors.Is(err, customerrors.ErrMaxDepthExceeded):
			c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, comments)
}

func (h *commentHandler) DeleteComment(c *ginext.Context) {
	idStr := c.Param("id")
	commentID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "неверный id комментария"})
		return
	}

	// В реальном приложении userID берётся из авторизации
	// Здесь для примера — query-параметр user_id
	userIDStr := c.Query("user_id")
	if userIDStr == "" {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "user_id не может быть пустым"})
		return
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "неверный id пользователя"})
		return
	}

	err = h.service.DeleteCommentTree(c.Request.Context(), userID, commentID)
	if err != nil {
		switch {
		case errors.Is(err, customerrors.ErrNotFound):
			c.JSON(http.StatusNotFound, ginext.H{"error": err.Error()})
		case errors.Is(err, customerrors.ErrActionForbidden):
			c.JSON(http.StatusForbidden, ginext.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		}
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *commentHandler) SearchComments(c *ginext.Context) {
	query := c.Query("query")
	if query == "" {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "запрос не может быть пустым"})
		return
	}

	if len(query) < 3 {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "запрос слишком короткий, минимум 3 символа"})
		return
	}

	page, err := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	if err != nil || page <= 0 {
		page = 1
	}

	limit, err := strconv.ParseInt(c.DefaultQuery("limit", "10"), 10, 64)
	if err != nil || limit <= 0 || limit > 100 {
		limit = 10
	}

	comments, err := h.service.SearchComments(c.Request.Context(), query, page, limit)
	if err != nil {
		switch {
		case errors.Is(err, customerrors.ErrSearchQueryTooShort):
			c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, comments)
}

// func (h * commentHandler) CreateUser(c *ginext.Context) {}  ToDo
