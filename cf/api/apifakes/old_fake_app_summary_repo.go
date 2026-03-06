package apifakes

import (
	"code.dash.sh/cli/v9/cf/errors"
	"code.dash.sh/cli/v9/cf/models"
)

type OldFakeAppSummaryRepo struct {
	GetSummariesInCurrentSpaceApps []models.Agent

	GetSummaryErrorCode string
	GetSummaryAppGUID   string
	GetSummarySummary   models.Agent
}

func (repo *OldFakeAppSummaryRepo) GetSummariesInCurrentSpace() (apps []models.Agent, apiErr error) {
	apps = repo.GetSummariesInCurrentSpaceApps
	return
}

func (repo *OldFakeAppSummaryRepo) GetSummary(appGUID string) (summary models.Agent, apiErr error) {
	repo.GetSummaryAppGUID = appGUID
	summary = repo.GetSummarySummary

	if repo.GetSummaryErrorCode != "" {
		apiErr = errors.NewHTTPError(400, repo.GetSummaryErrorCode, "Error")
	}

	return
}
