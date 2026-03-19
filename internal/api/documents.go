package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/VanshDevChoudhary/synapse/internal/store"
	"github.com/VanshDevChoudhary/synapse/pkg/types"
)

// DocumentHandler serves document REST endpoints.
type DocumentHandler struct {
	docs     *store.DocumentStore
	channels *store.ChannelStore
}

// NewDocumentHandler wires up the document handler.
func NewDocumentHandler(docs *store.DocumentStore, channels *store.ChannelStore) *DocumentHandler {
	return &DocumentHandler{docs: docs, channels: channels}
}

type createDocumentRequest struct {
	Title     string `json:"title"`
	ChannelID string `json:"channel_id"`
}

// CreateDocument creates a new document in a channel.
func (h *DocumentHandler) CreateDocument(w http.ResponseWriter, r *http.Request) {
	claims := UserFromContext(r.Context())

	var req createDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" || req.ChannelID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title and channel_id required"})
		return
	}

	ok, err := h.channels.IsMember(r.Context(), req.ChannelID, claims.UserID)
	if err != nil || !ok {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "not a channel member"})
		return
	}

	doc, err := h.docs.CreateDocument(r.Context(), req.Title, req.ChannelID, claims.UserID)
	if err != nil {
		slog.Error("create document failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong"})
		return
	}

	writeJSON(w, http.StatusCreated, doc)
}

type documentResponse struct {
	*types.Document
	Blocks    []types.DocumentBlock  `json:"blocks"`
	Conflicts []types.ConflictMarker `json:"conflicts"`
}

// GetDocument returns a document with its blocks and unresolved conflicts.
func (h *DocumentHandler) GetDocument(w http.ResponseWriter, r *http.Request) {
	docID := r.PathValue("id")

	doc, err := h.docs.GetDocument(r.Context(), docID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "document not found"})
		return
	}

	blocks, err := h.docs.GetBlocks(r.Context(), docID)
	if err != nil {
		slog.Error("get blocks failed", "err", err)
		blocks = []types.DocumentBlock{}
	}
	if blocks == nil {
		blocks = []types.DocumentBlock{}
	}

	conflicts, err := h.docs.GetConflicts(r.Context(), docID)
	if err != nil {
		slog.Error("get conflicts failed", "err", err)
		conflicts = []types.ConflictMarker{}
	}
	if conflicts == nil {
		conflicts = []types.ConflictMarker{}
	}

	writeJSON(w, http.StatusOK, documentResponse{
		Document:  doc,
		Blocks:    blocks,
		Conflicts: conflicts,
	})
}

// GetOperations returns the operation log for a document.
func (h *DocumentHandler) GetOperations(w http.ResponseWriter, r *http.Request) {
	docID := r.PathValue("id")

	ops, err := h.docs.GetOperationLog(r.Context(), docID)
	if err != nil {
		slog.Error("get operations failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong"})
		return
	}
	if ops == nil {
		ops = []types.DocumentOperation{}
	}

	writeJSON(w, http.StatusOK, ops)
}

type resolveConflictRequest struct {
	Resolution string `json:"resolution"`
}

// ResolveConflict resolves a conflict marker.
func (h *DocumentHandler) ResolveConflict(w http.ResponseWriter, r *http.Request) {
	claims := UserFromContext(r.Context())
	docID := r.PathValue("id")
	conflictID := r.PathValue("cid")

	var req resolveConflictRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if err := h.docs.ResolveConflictMarker(r.Context(), docID, conflictID, claims.UserID, req.Resolution); err != nil {
		slog.Error("resolve conflict failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "resolved"})
}

// ListDocuments returns all documents in a channel.
func (h *DocumentHandler) ListDocuments(w http.ResponseWriter, r *http.Request) {
	channelID := r.PathValue("id")

	docs, err := h.docs.GetDocumentsByChannel(r.Context(), channelID)
	if err != nil {
		slog.Error("list documents failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong"})
		return
	}
	if docs == nil {
		docs = []types.Document{}
	}

	writeJSON(w, http.StatusOK, docs)
}
