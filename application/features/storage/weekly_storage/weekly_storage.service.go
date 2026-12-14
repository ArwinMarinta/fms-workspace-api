package weekly_storage

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"fms-workspace-api/application/features/storage/weekly_storage_item"
	"fms-workspace-api/application/helpers"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrInvalidRequest   = errors.New("invalid weekly storage request")
	ErrDuplicateWeek    = errors.New("weekly storage already exists")
	ErrDuplicateStorage = errors.New("duplicate storage item")
	ErrWeekChanged      = errors.New("week cannot be changed")
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func validateWeekID(weekID int) error {
	year := weekID / 100
	week := weekID % 100

	if year < 2000 || year > 9999 {
		return fmt.Errorf("%w: invalid year", ErrInvalidRequest)
	}

	// December 28 selalu berada pada ISO Week terakhir.
	_, maxWeek := time.Date(
		year,
		time.December,
		28,
		0, 0, 0, 0,
		time.UTC,
	).ISOWeek()

	if week < 1 || week > maxWeek {
		return fmt.Errorf("%w: invalid week number", ErrInvalidRequest)
	}

	return nil
}

func validateRequest(request CreateWeeklyStorageRequest) error {
	if err := validateWeekID(request.WeekID); err != nil {
		return err
	}

	if len(request.Items) == 0 {
		return fmt.Errorf(
			"%w: storage items are required",
			ErrInvalidRequest,
		)
	}

	storageIDs := make(map[int]bool)

	for _, item := range request.Items {
		if item.StorageID <= 0 {
			return fmt.Errorf(
				"%w: invalid storage ID",
				ErrInvalidRequest,
			)
		}

		if storageIDs[item.StorageID] {
			return fmt.Errorf(
				"%w: storage_id %d",
				ErrDuplicateStorage,
				item.StorageID,
			)
		}

		storageIDs[item.StorageID] = true

		if item.TotalGB == nil ||
			item.UsedGB == nil ||
			item.AvailableGB == nil {
			return fmt.Errorf(
				"%w: capacity fields are required for storage_id %d",
				ErrInvalidRequest,
				item.StorageID,
			)
		}

		total := helpers.RoundStorage(*item.TotalGB)
		used := helpers.RoundStorage(*item.UsedGB)
		available := helpers.RoundStorage(*item.AvailableGB)

		if math.IsNaN(total) || math.IsInf(total, 0) ||
			math.IsNaN(used) || math.IsInf(used, 0) ||
			math.IsNaN(available) || math.IsInf(available, 0) {
			return fmt.Errorf(
				"%w: invalid capacity number",
				ErrInvalidRequest,
			)
		}

		if total <= 0 || used < 0 || available < 0 {
			return fmt.Errorf(
				"%w: invalid capacity for storage_id %d",
				ErrInvalidRequest,
				item.StorageID,
			)
		}

		if used > total || available > total {
			return fmt.Errorf(
				"%w: used or available exceeds total for storage_id %d",
				ErrInvalidRequest,
				item.StorageID,
			)
		}

		// Toleransi 0.001 GB untuk pembulatan desimal.
		if used+available > total+0.001 {
			return fmt.Errorf(
				"%w: used plus available exceeds total for storage_id %d",
				ErrInvalidRequest,
				item.StorageID,
			)
		}
	}

	return nil
}

func buildStorageItems(
	weeklyStorageID uuid.UUID,
	requests []WeeklyStorageItemRequest,
) []weekly_storage_item.WeeklyStorageItem {
	result := make(
		[]weekly_storage_item.WeeklyStorageItem,
		0,
		len(requests),
	)

	for _, request := range requests {
		result = append(
			result,
			weekly_storage_item.WeeklyStorageItem{
				WeeklyStorageID: weeklyStorageID,
				StorageID:       request.StorageID,
				TotalGB:         helpers.RoundStorage(*request.TotalGB),
				UsedGB:          helpers.RoundStorage(*request.UsedGB),
				AvailableGB:     helpers.RoundStorage(*request.AvailableGB),
				Remarks:         request.Remarks,
			},
		)
	}

	return result
}

func (s *Service) buildItemResponse(
	item weekly_storage_item.WeeklyStorageItem,
	previous *weekly_storage_item.PreviousStorageItem,
) WeeklyStorageItemResponse {
	result := WeeklyStorageItemResponse{
		WeeklyStorageItem: item,
		UsagePercentage: helpers.CalculateStorageUsage(
			item.TotalGB,
			item.UsedGB,
		),
	}

	if previous == nil {
		return result
	}

	previousWeekID := previous.WeekID
	previousTotalGB := previous.TotalGB
	previousUsedGB := previous.UsedGB

	usedGrowth := helpers.CalculateStorageGrowth(
		previous.UsedGB,
		item.UsedGB,
	)

	capacityGrowth := helpers.CalculateStorageGrowth(
		previous.TotalGB,
		item.TotalGB,
	)

	result.PreviousWeekID = &previousWeekID
	result.PreviousTotalGB = &previousTotalGB
	result.PreviousUsedGB = &previousUsedGB
	result.UsedGrowthGB = &usedGrowth
	result.CapacityGrowthGB = &capacityGrowth

	result.UsedGrowthPercentage =
		helpers.CalculateStorageGrowthPercentage(
			previous.UsedGB,
			item.UsedGB,
		)

	return result
}

func (s *Service) getDetail(
	db *gorm.DB,
	id uuid.UUID,
) (*WeeklyStorageResponse, error) {
	repository := NewRepository(db)
	itemRepository := weekly_storage_item.NewRepository(db)

	report, err := repository.FindByID(id)

	if err != nil {
		return nil, err
	}

	items, err := itemRepository.FindByWeeklyStorageID(id)

	if err != nil {
		return nil, err
	}

	result := make(
		[]WeeklyStorageItemResponse,
		0,
		len(items),
	)

	for _, item := range items {
		previous, err := itemRepository.FindPrevious(
			item.StorageID,
			report.WeekID,
		)

		if errors.Is(err, gorm.ErrRecordNotFound) {
			previous = nil
		} else if err != nil {
			return nil, err
		}

		result = append(
			result,
			s.buildItemResponse(item, previous),
		)
	}

	return &WeeklyStorageResponse{
		WeeklyStorage: *report,
		Items:         result,
	}, nil
}

// GET ALL WEEKLY STORAGE
func (s *Service) FindAll(
	ctx context.Context,
	request WeeklyStorageQuery,
) (*WeeklyStorageListResponse, error) {
	if request.Page <= 0 {
		request.Page = 1
	}

	if request.Limit <= 0 {
		request.Limit = 10
	}

	if request.Limit > 100 {
		request.Limit = 100
	}

	if request.WeekID > 0 {
		if err := validateWeekID(request.WeekID); err != nil {
			return nil, err
		}
	}

	db := s.db.WithContext(ctx)
	repository := NewRepository(db)
	itemRepository := weekly_storage_item.NewRepository(db)

	reports, total, err := repository.FindAll(request)

	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(reports))

	for _, report := range reports {
		ids = append(ids, report.ID)
	}

	items, err := itemRepository.FindByWeeklyStorageIDs(ids)

	if err != nil {
		return nil, err
	}

	itemMap := make(
		map[uuid.UUID][]weekly_storage_item.WeeklyStorageItem,
	)

	for _, item := range items {
		itemMap[item.WeeklyStorageID] = append(
			itemMap[item.WeeklyStorageID],
			item,
		)
	}

	result := make(
		[]WeeklyStorageResponse,
		0,
		len(reports),
	)

	for _, report := range reports {
		reportItems := make(
			[]WeeklyStorageItemResponse,
			0,
		)

		for _, item := range itemMap[report.ID] {
			previous, err := itemRepository.FindPrevious(
				item.StorageID,
				report.WeekID,
			)

			if errors.Is(err, gorm.ErrRecordNotFound) {
				previous = nil
			} else if err != nil {
				return nil, err
			}

			reportItems = append(
				reportItems,
				s.buildItemResponse(item, previous),
			)
		}

		result = append(
			result,
			WeeklyStorageResponse{
				WeeklyStorage: report,
				Items:         reportItems,
			},
		)
	}

	totalPages := (total + int64(request.Limit) - 1) /
		int64(request.Limit)

	return &WeeklyStorageListResponse{
		Items: result,
		Pagination: Pagination{
			Page:       request.Page,
			Limit:      request.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// GET DETAIL WEEKLY STORAGE
func (s *Service) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*WeeklyStorageResponse, error) {
	return s.getDetail(s.db.WithContext(ctx), id)
}

// GET LATEST WEEKLY STORAGE
func (s *Service) FindLatest(
	ctx context.Context,
) (*WeeklyStorageResponse, error) {
	db := s.db.WithContext(ctx)
	repository := NewRepository(db)

	report, err := repository.FindLatest()

	if err != nil {
		return nil, err
	}

	return s.getDetail(db, report.ID)
}

// CREATE WEEKLY STORAGE
func (s *Service) Create(
	ctx context.Context,
	request CreateWeeklyStorageRequest,
	userID uuid.UUID,
) (*WeeklyStorageResponse, error) {
	if err := validateRequest(request); err != nil {
		return nil, err
	}

	var result *WeeklyStorageResponse

	err := s.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			repository := NewRepository(tx)
			itemRepository := weekly_storage_item.NewRepository(tx)

			_, err := repository.FindByWeekID(request.WeekID)

			if err == nil {
				return ErrDuplicateWeek
			}

			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}

			report := &WeeklyStorage{
				WeekID:      request.WeekID,
				Notes:       request.Notes,
				CreatedByID: userID,
			}

			if err := repository.Create(report); err != nil {
				return err
			}

			items := buildStorageItems(
				report.ID,
				request.Items,
			)

			if err := itemRepository.CreateMany(items); err != nil {
				return err
			}

			result, err = s.getDetail(tx, report.ID)

			return err
		},
	)

	if err != nil {
		return nil, err
	}

	return result, nil
}

// UPDATE WEEKLY STORAGE
func (s *Service) Update(
	ctx context.Context,
	id uuid.UUID,
	request UpdateWeeklyStorageRequest,
) (*WeeklyStorageResponse, error) {
	var result *WeeklyStorageResponse

	err := s.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			repository := NewRepository(tx)
			itemRepository := weekly_storage_item.NewRepository(tx)

			report, err := repository.FindByIDForUpdate(id)

			if err != nil {
				return err
			}

			existingItems, err := itemRepository.
				FindByWeeklyStorageID(id)

			if err != nil {
				return err
			}

			if request.WeekID != report.WeekID {
				return ErrWeekChanged
			}

			existingCapacity := make(map[int]float64)

			for _, item := range existingItems {
				existingCapacity[item.StorageID] = item.TotalGB
			}

			// Gunakan kapasitas yang tersimpan ketika
			// mengedit laporan historis.
			for index := range request.Items {
				item := &request.Items[index]

				total, exists := existingCapacity[item.StorageID]

				if exists {
					snapshot := total
					item.TotalGB = &snapshot
				}
			}

			if err := validateRequest(request); err != nil {
				return err
			}

			report.Notes = request.Notes

			if err := repository.Update(report); err != nil {
				return err
			}

			items := buildStorageItems(id, request.Items)

			if err := itemRepository.Replace(id, items); err != nil {
				return err
			}

			result, err = s.getDetail(tx, id)

			return err
		},
	)

	if err != nil {
		return nil, err
	}

	return result, nil
}

// DELETE WEEKLY STORAGE
func (s *Service) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	return s.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			repository := NewRepository(tx)

			if _, err := repository.FindByIDForUpdate(id); err != nil {
				return err
			}

			return repository.Delete(id)
		},
	)
}

// GET STORAGE TRENDS
func (s *Service) FindTrends(
	ctx context.Context,
	request StorageTrendQuery,
) ([]StorageTrendItem, error) {
	db := s.db.WithContext(ctx)

	repository := weekly_storage_item.NewRepository(db)

	history, err := repository.FindHistory(request.StorageID)

	if err != nil {
		return nil, err
	}

	result := make([]StorageTrendItem, 0)

	previousItems := make(
		map[int]weekly_storage_item.StorageHistoryItem,
	)

	for _, item := range history {
		trend := StorageTrendItem{
			WeeklyStorageID: item.WeeklyStorageID,
			WeekID:          item.WeekID,
			StorageID:       item.StorageID,
			TotalGB:         item.TotalGB,
			UsedGB:          item.UsedGB,
			AvailableGB:     item.AvailableGB,
			UsagePercentage: helpers.CalculateStorageUsage(
				item.TotalGB,
				item.UsedGB,
			),
		}

		previous, exists := previousItems[item.StorageID]

		if exists {
			previousWeekID := previous.WeekID

			usedGrowth := helpers.CalculateStorageGrowth(
				previous.UsedGB,
				item.UsedGB,
			)

			capacityGrowth := helpers.CalculateStorageGrowth(
				previous.TotalGB,
				item.TotalGB,
			)

			trend.PreviousWeekID = &previousWeekID
			trend.UsedGrowthGB = &usedGrowth
			trend.CapacityGrowthGB = &capacityGrowth
		}

		previousItems[item.StorageID] = item

		if request.Year > 0 && item.WeekID/100 != request.Year {
			continue
		}

		result = append(result, trend)
	}

	return result, nil
}
