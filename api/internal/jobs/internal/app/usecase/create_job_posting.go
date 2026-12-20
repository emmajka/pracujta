package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"pracujta/internal/jobs/internal/domain"
	"pracujta/internal/jobs/internal/domain/category"
	"pracujta/internal/jobs/internal/domain/location"
	"pracujta/internal/jobs/internal/domain/skill"
	"pracujta/internal/jobs/internal/port/in"
	"pracujta/internal/jobs/internal/port/out"
)

var _ in.CreateJobPostingUseCase = (*CreateJobPosting)(nil)

const maxPublicIDAttempts = 5

type CreateJobPosting struct {
	txProvider                   out.TxProvider
	jobPostingRepo               out.JobPostingRepo
	jobPostingLocationRepo       out.JobPostingLocationRepo
	jobPostingContractOptionRepo out.JobPostingContractOptionRepo
	jobPostingSkillRepo          out.JobPostingSkillRepo
	jobPostingCategoryRepo       out.JobPostingCategoryRepo
	locationRepo                 out.LocationRepo
	skillRepo                    out.SkillRepo
	categoryRepo                 out.CategoryRepo
	employerClient               out.EmployerClient
	uuidGen                      out.UUIDGenerator
	publicIDGen                  out.PublicIDGenerator
}

func NewCreateJobPosting(
	txProvider out.TxProvider,
	jobPostingRepo out.JobPostingRepo,
	jobPostingLocationRepo out.JobPostingLocationRepo,
	jobPostingContractOptionRepo out.JobPostingContractOptionRepo,
	jobPostingSkillRepo out.JobPostingSkillRepo,
	jobPostingCategoryRepo out.JobPostingCategoryRepo,
	locationRepo out.LocationRepo,
	skillRepo out.SkillRepo,
	categoryRepo out.CategoryRepo,
	employerClient out.EmployerClient,
	uuidGen out.UUIDGenerator,
	publicIDGen out.PublicIDGenerator,
) *CreateJobPosting {
	return &CreateJobPosting{
		txProvider:                   txProvider,
		jobPostingRepo:               jobPostingRepo,
		jobPostingLocationRepo:       jobPostingLocationRepo,
		jobPostingContractOptionRepo: jobPostingContractOptionRepo,
		jobPostingSkillRepo:          jobPostingSkillRepo,
		jobPostingCategoryRepo:       jobPostingCategoryRepo,
		locationRepo:                 locationRepo,
		skillRepo:                    skillRepo,
		categoryRepo:                 categoryRepo,
		employerClient:               employerClient,
		uuidGen:                      uuidGen,
		publicIDGen:                  publicIDGen,
	}
}

func (u *CreateJobPosting) Create(ctx context.Context, cmd in.CreateJobPostingCommand) (*domain.JobPosting, error) {
	employer, err := u.lookUpEmployer(ctx, cmd.EmployerPublicID)
	if err != nil {
		return nil, err
	}

	placeTypeByCode, err := u.lookUpPlaceTypes(ctx, cmd.Locations)
	if err != nil {
		return nil, err
	}

	knownSkills, err := u.lookUpSkills(ctx, cmd.Skills)
	if err != nil {
		return nil, err
	}

	leafByCode, err := u.lookUpCategories(ctx, cmd.Categories)
	if err != nil {
		return nil, err
	}

	for attempt := 1; ; attempt++ {
		draft, err := u.newDraft(cmd, employer, placeTypeByCode, knownSkills, leafByCode)
		if err != nil {
			return nil, err
		}

		// A failed insert aborts its transaction, so each attempt needs a new one.
		err = u.txProvider.InTx(ctx, func(ctx context.Context) error {
			return u.saveDraft(ctx, draft)
		})
		if errors.Is(err, out.ErrPublicIDTaken) && attempt < maxPublicIDAttempts {
			slog.WarnContext(ctx, "public id taken", "attempt", attempt)

			continue
		}
		if err != nil {
			return nil, fmt.Errorf("save job posting draft: %w", err)
		}

		return draft, nil
	}
}

// lookUpEmployer returns a nil employer when the ID is broken or unknown.
// NewDraft reports the field error, so it names every broken field at once.
func (u *CreateJobPosting) lookUpEmployer(ctx context.Context, rawPublicID string) (*domain.Employer, error) {
	publicID, problems := domain.NewEmployerPublicID(rawPublicID)
	if len(problems) > 0 {
		return nil, nil //nolint:nilnil // see the doc comment
	}

	employer, err := u.employerClient.GetByPublicID(ctx, publicID)
	if errors.Is(err, domain.ErrEmployerNotFound) {
		return nil, nil //nolint:nilnil // see the doc comment
	}
	if err != nil {
		return nil, fmt.Errorf("get employer by public id: %w", err)
	}

	return &employer, nil
}

func (u *CreateJobPosting) lookUpPlaceTypes(
	ctx context.Context,
	locations []location.Input,
) (map[string]location.PlaceType, error) {
	codes := location.Codes(locations)
	if len(codes) == 0 {
		return nil, nil
	}

	placeTypeByCode, err := u.locationRepo.GetTypesByCodes(ctx, codes)
	if err != nil {
		return nil, fmt.Errorf("get location types by codes: %w", err)
	}

	return placeTypeByCode, nil
}

func (u *CreateJobPosting) lookUpSkills(ctx context.Context, skills []string) (map[string]struct{}, error) {
	codes := skill.Codes(skills)
	if len(codes) == 0 {
		return nil, nil
	}

	knownSkills, err := u.skillRepo.GetExistingCodes(ctx, codes)
	if err != nil {
		return nil, fmt.Errorf("get existing skill codes: %w", err)
	}

	return knownSkills, nil
}

func (u *CreateJobPosting) lookUpCategories(ctx context.Context, categories []string) (map[string]bool, error) {
	codes := category.Codes(categories)
	if len(codes) == 0 {
		return nil, nil
	}

	leafByCode, err := u.categoryRepo.GetLeafByCodes(ctx, codes)
	if err != nil {
		return nil, fmt.Errorf("get category leaves by codes: %w", err)
	}

	return leafByCode, nil
}

func (u *CreateJobPosting) saveDraft(ctx context.Context, draft *domain.JobPosting) error {
	if err := u.jobPostingRepo.Create(ctx, draft); err != nil {
		return fmt.Errorf("create job posting: %w", err)
	}
	if err := u.jobPostingLocationRepo.Create(ctx, draft.ID, draft.Locations); err != nil {
		return fmt.Errorf("create job posting locations: %w", err)
	}
	if err := u.jobPostingContractOptionRepo.Create(ctx, draft.ID, draft.ContractOptions); err != nil {
		return fmt.Errorf("create job posting contract options: %w", err)
	}
	if err := u.jobPostingSkillRepo.Create(ctx, draft.ID, draft.Skills); err != nil {
		return fmt.Errorf("create job posting skills: %w", err)
	}
	if err := u.jobPostingCategoryRepo.Create(ctx, draft.ID, draft.Categories); err != nil {
		return fmt.Errorf("create job posting categories: %w", err)
	}

	return nil
}

// newDraft makes a draft with fresh IDs, so a retry never reuses an ID.
func (u *CreateJobPosting) newDraft(
	cmd in.CreateJobPostingCommand,
	employer *domain.Employer,
	placeTypeByCode map[string]location.PlaceType,
	knownSkills map[string]struct{},
	leafByCode map[string]bool,
) (*domain.JobPosting, error) {
	id, err := u.uuidGen.NewUUID()
	if err != nil {
		return nil, fmt.Errorf("generate job posting uuid: %w", err)
	}

	publicID := domain.JobPostingPublicID(u.publicIDGen.NewPublicID())

	draft, err := domain.NewDraft(
		domain.JobPostingID(id),
		publicID,
		cmd.Title,
		cmd.EmployerPublicID,
		employer,
		cmd.Description,
		cmd.Apply,
		cmd.WorkTime,
		cmd.Seniority,
		cmd.Locations,
		placeTypeByCode,
		cmd.ContractOptions,
		cmd.Skills,
		knownSkills,
		cmd.Categories,
		leafByCode,
	)
	if err != nil {
		return nil, fmt.Errorf("new job posting draft: %w", err)
	}

	return draft, nil
}
