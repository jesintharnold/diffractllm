package server

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"diffractllm/internal/governance/budget"
	"diffractllm/internal/storage/sqlstore"
)

// --------- Budget handlers -------------
func (ds *DiffractLLMServer) budgetErr(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, sqlstore.ErrBudgetNotFound):
		adminErr(c, http.StatusNotFound, "budget not found")
	case errors.Is(err, sqlstore.ErrBudgetNameTaken):
		adminErr(c, http.StatusConflict, err.Error())
	case errors.Is(err, sqlstore.ErrBudgetBound):
		adminErr(c, http.StatusConflict, "this budget cannot be deleted while it is bound to an active key; disable or delete that key first")
	case errors.Is(err, sqlstore.ErrInvalidBudget):
		adminErr(c, http.StatusBadRequest, strings.TrimPrefix(err.Error(), sqlstore.ErrInvalidBudget.Error()+": "))
	default:
		ds.logger.Error(op+" budget", zap.Error(err))
		adminErr(c, http.StatusInternalServerError, op+" budget failed")
	}
}

func (ds *DiffractLLMServer) budgetView(row *sqlstore.StoreBudget) *budget.Budget {
	b := row.ToCore()
	if spend, requests, windowStart, ok := ds.governance.BudgetCache.Live(row.ID); ok {
		b.TotalSpend, b.RequestCount, b.LastBudgetRefreshAt = spend, requests, windowStart
	}
	return b
}

func (ds *DiffractLLMServer) getBudget(c *gin.Context) {
	row, err := ds.dbStore.GetBudget(c.Param("id"))
	if err != nil {
		ds.budgetErr(c, "get", err)
		return
	}
	c.JSON(http.StatusOK, ds.budgetView(row))
}

func (ds *DiffractLLMServer) createBudget(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, adminMaxBody)
	var payload budget.Budget
	if err := c.ShouldBindJSON(&payload); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	row, err := ds.dbStore.CreateBudget(payload)
	if err != nil {
		ds.budgetErr(c, "create", err)
		return
	}
	ds.governance.BudgetCache.UpsertBudget(row.ToCore())
	c.JSON(http.StatusCreated, row.ToCore())
}

type updateBudgetRequest struct {
	Name           string `json:"name"`
	BudgetLimit    int64  `json:"budget_limit"` // nano-USD
	BudgetDuration string `json:"budget_duration"`
	Enforce        *bool  `json:"enforce"`
}

func (ds *DiffractLLMServer) updateBudget(c *gin.Context) {
	id := c.Param("id")
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, adminMaxBody)

	var payload updateBudgetRequest
	if err := c.ShouldBindJSON(&payload); err != nil {
		adminErr(c, http.StatusBadRequest, err.Error())
		return
	}

	existing, err := ds.dbStore.GetBudget(id)
	if err != nil {
		ds.budgetErr(c, "update", err)
		return
	}
	if payload.Name != "" && payload.Name != existing.Name {
		adminErr(c, http.StatusBadRequest, "a budget's name cannot be changed")
		return
	}

	row, err := ds.dbStore.UpdateBudget(id, budget.Budget{
		BudgetLimit: payload.BudgetLimit, BudgetDuration: payload.BudgetDuration, Enforce: payload.Enforce,
	})
	if err != nil {
		ds.budgetErr(c, "update", err)
		return
	}
	ds.governance.BudgetCache.UpsertBudget(row.ToCore())
	c.JSON(http.StatusOK, ds.budgetView(row))
}

func (ds *DiffractLLMServer) deleteBudget(c *gin.Context) {
	id := c.Param("id")
	if err := ds.dbStore.DeleteBudget(id); err != nil {
		ds.budgetErr(c, "delete", err)
		return
	}
	ds.governance.BudgetCache.DeleteBudget(id)
	c.Status(http.StatusNoContent)
}

func (ds *DiffractLLMServer) listBudgets(c *gin.Context) {
	rows, err := ds.dbStore.ListBudgets()
	if err != nil {
		adminErr(c, http.StatusInternalServerError, "listing budgets")
		return
	}
	out := make([]*budget.Budget, len(rows))
	for i := range rows {
		out[i] = ds.budgetView(&rows[i])
	}
	c.JSON(http.StatusOK, out)
}
