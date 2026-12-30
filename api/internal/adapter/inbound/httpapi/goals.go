package httpapi

import (
	"net/http"
	"time"

	"github.com/AndreeJait/go-corekit/httpx"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
	"github.com/AndreeJait/open-bot-transaction/api/internal/core/service"
)

// Goal is the JSON form of a savings goal and where it stands today.
type Goal struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Target    int64       `json:"target"`
	Saved     int64       `json:"saved"`
	StartedOn domain.Date `json:"started_on"`
	Deadline  domain.Date `json:"deadline"`
	Status    string      `json:"status"`
	Percent   int64       `json:"percent"`
	Expected  int64       `json:"expected"`
	Behind    int64       `json:"behind"`
	DaysLeft  int         `json:"days_left"`
	PerMonth  int64       `json:"per_month"`
}

func (h *Handler) toGoal(ws domain.Workspace) func(domain.Goal) Goal {
	today := ws.Today(h.now())
	return func(g domain.Goal) Goal {
		p := g.Progress(today)
		return Goal{ID: g.ID, Name: g.Name, Target: g.Target, Saved: g.Saved, StartedOn: g.StartedOn, Deadline: g.Deadline, Status: string(p.Status),
			Percent: p.Percent, Expected: p.Expected, Behind: p.Behind, DaysLeft: p.DaysLeft, PerMonth: p.PerMonth}
	}
}

// GoalEntry is the JSON form of money put into a goal.
type GoalEntry struct {
	ID        string    `json:"id"`
	Amount    int64     `json:"amount"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"created_at"`
}

func toGoalEntry(e domain.GoalEntry) GoalEntry {
	return GoalEntry{ID: e.ID, Amount: e.Amount, Source: string(e.Source), CreatedAt: e.CreatedAt}
}

type goalRequest struct {
	Name     string `json:"name"`
	Target   int64  `json:"target"`
	Deadline string `json:"deadline"`
	Saved    int64  `json:"saved"` // only for a new goal
}

func (g goalRequest) goal() service.NewGoal {
	return service.NewGoal{Name: g.Name, Target: g.Target, Deadline: domain.Date(g.Deadline), Saved: g.Saved}
}

func (h *Handler) listGoals(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	list, err := h.goals.List(r.Context(), ws)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"items": convert(list, h.toGoal(ws))})
}

func (h *Handler) createGoal(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	var req goalRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	g, err := h.goals.Create(r.Context(), ws, caller(r).ID, domain.Web, req.goal())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, h.toGoal(ws)(g))
	return nil
}

func (h *Handler) updateGoal(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	var req goalRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	g, err := h.goals.Update(r.Context(), ws, r.PathValue("id"), req.goal())
	if err != nil {
		return err
	}
	return ok(w, h.toGoal(ws)(g))
}

func (h *Handler) deleteGoal(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	if err := h.goals.Delete(r.Context(), ws, r.PathValue("id")); err != nil {
		return err
	}
	return none(w)
}

func (h *Handler) listGoalEntries(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	list, err := h.goals.Entries(r.Context(), ws, r.PathValue("id"))
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"items": convert(list, toGoalEntry)})
}

func (h *Handler) createGoalEntry(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	var req struct {
		Amount int64 `json:"amount"` // negative takes money out
	}
	if err := httpx.DecodeJSON(r, &req); err != nil {
		return err
	}
	g, _, err := h.goals.Save(r.Context(), ws, caller(r).ID, domain.Web, r.PathValue("id"), req.Amount)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, h.toGoal(ws)(g))
	return nil
}

func (h *Handler) deleteGoalEntry(w http.ResponseWriter, r *http.Request, ws domain.Workspace) error {
	g, _, err := h.goals.DeleteEntry(r.Context(), ws, r.PathValue("id"), r.PathValue("entry"))
	if err != nil {
		return err
	}
	return ok(w, h.toGoal(ws)(g))
}
