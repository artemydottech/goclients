package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/artemydottech/goclients/internal/models"
)

type stubAppointmentRepo struct {
	created  models.Appointment
	calls    int
	overlap  bool
	existing *models.Appointment
	moved    models.Appointment
	moves    int

	statusUpdates []models.AppointmentStatus
}

func (r *stubAppointmentRepo) Create(_ context.Context, a models.Appointment) (int64, error) {
	r.calls++
	r.created = a
	return 11, nil
}

func (r *stubAppointmentRepo) GetAllAppointments(context.Context, models.Page) ([]models.Appointment, error) {
	return nil, nil
}

func (r *stubAppointmentRepo) GetAppointmentsByEmployee(context.Context, int, time.Time, time.Time, models.Page) ([]models.Appointment, error) {
	return nil, nil
}

func (r *stubAppointmentRepo) GetAppointmentsByClient(context.Context, int, models.Page) ([]models.Appointment, error) {
	return nil, nil
}

func (r *stubAppointmentRepo) GetAppointmentById(context.Context, int) (models.Appointment, error) {
	if r.existing == nil {
		return models.Appointment{}, models.ErrNotFound
	}
	return *r.existing, nil
}

func (r *stubAppointmentRepo) MoveIfFree(_ context.Context, _ int, a models.Appointment) (bool, error) {
	if r.overlap {
		return true, nil
	}
	r.moves++
	r.moved = a
	return false, nil
}

func (r *stubAppointmentRepo) CreateIfFree(ctx context.Context, a models.Appointment) (int64, bool, error) {
	if r.overlap {
		return 0, true, nil
	}
	id, err := r.Create(ctx, a)
	return id, false, err
}

func (r *stubAppointmentRepo) UpdateStatus(_ context.Context, _ int, status models.AppointmentStatus) error {
	r.statusUpdates = append(r.statusUpdates, status)
	return nil
}

func (r *stubAppointmentRepo) DeleteAppointmentById(context.Context, int) error { return nil }

func (r *stubAppointmentRepo) GetClientStats(_ context.Context, clientID int, _ time.Time) (models.ClientStats, error) {
	return models.ClientStats{ClientID: clientID, Appointments: 3}, nil
}

type stubClientLookup struct {
	client models.Client
	err    error
}

func (l stubClientLookup) GetClientById(context.Context, int) (models.Client, error) {
	return l.client, l.err
}

type stubAssignments struct {
	performs bool
}

func (a stubAssignments) EmployeePerformsService(context.Context, int, int) (bool, error) {
	return a.performs, nil
}

func newAppointmentService(repo *stubAppointmentRepo, opts ...func(*AppointmentService)) *AppointmentService {
	svc := NewAppointmentService(
		repo,
		stubClientLookup{client: models.Client{ID: 1, CompanyID: 10}},
		stubEmployeeLookup{employee: models.Employee{ID: 2, CompanyID: 10}},
		stubServiceLookup{byID: map[int]models.Service{
			3: {ID: 3, CompanyID: 10, Duration: 90},
		}},
		stubAssignments{performs: true},
		workingDay("10:00", "20:00"),
		utcCompany,
		noTimeOff,
	)
	svc.now = func() time.Time { return slotsDate.AddDate(0, 0, -1) }

	for _, opt := range opts {
		opt(svc)
	}

	return svc
}

func futureBooking() models.Appointment {
	return models.Appointment{
		ClientID:   1,
		EmployeeID: 2,
		ServiceID:  3,
		StartsAt:   slotsDate.Add(12 * time.Hour),
	}
}

func TestBookComputesEndFromServiceDuration(t *testing.T) {
	repo := &stubAppointmentRepo{}

	booking := futureBooking()
	booking.EndsAt = booking.StartsAt.Add(5 * time.Minute)

	if _, err := newAppointmentService(repo).Book(context.Background(), booking); err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	got := repo.created.EndsAt.Sub(repo.created.StartsAt)
	if got != 90*time.Minute {
		t.Errorf("длительность записи %v, ожидалось 90m — конец из тела запроса игнорируется", got)
	}
}

func TestBookDefaultsToPending(t *testing.T) {
	repo := &stubAppointmentRepo{}

	if _, err := newAppointmentService(repo).Book(context.Background(), futureBooking()); err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if repo.created.Status != models.AppointmentPending {
		t.Errorf("статус %q, ожидался pending", repo.created.Status)
	}
}

func TestBookStampsTheCompanyFromTheEmployee(t *testing.T) {
	repo := &stubAppointmentRepo{}

	booking := futureBooking()
	booking.CompanyID = 999

	if _, err := newAppointmentService(repo).Book(context.Background(), booking); err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if repo.created.CompanyID != 10 {
		t.Errorf("company_id %d, ожидался 10 — компания берётся у сотрудника", repo.created.CompanyID)
	}
}

func TestBookRejectsPastAndZeroTime(t *testing.T) {
	cases := map[string]time.Time{
		"прошлое":      time.Now().Add(-time.Hour),
		"нулевое":      {},
		"ровно сейчас": time.Now().Add(-time.Millisecond),
	}

	for name, startsAt := range cases {
		t.Run(name, func(t *testing.T) {
			repo := &stubAppointmentRepo{}

			booking := futureBooking()
			booking.StartsAt = startsAt

			_, err := newAppointmentService(repo).Book(context.Background(), booking)

			var validationErr models.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("ожидалась ValidationError, получено %v", err)
			}

			if repo.calls != 0 {
				t.Error("запись не должна сохраняться")
			}
		})
	}
}

func TestBookRejectsBusyEmployee(t *testing.T) {
	repo := &stubAppointmentRepo{overlap: true}

	_, err := newAppointmentService(repo).Book(context.Background(), futureBooking())

	var validationErr models.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидалась ValidationError, получено %v", err)
	}

	if repo.calls != 0 {
		t.Error("пересекающаяся запись не должна сохраняться")
	}
}

func TestBookRejectsEmployeeWhoDoesNotPerformTheService(t *testing.T) {
	repo := &stubAppointmentRepo{}

	svc := NewAppointmentService(
		repo,
		stubClientLookup{client: models.Client{ID: 1, CompanyID: 10}},
		stubEmployeeLookup{employee: models.Employee{ID: 2, CompanyID: 10}},
		stubServiceLookup{byID: map[int]models.Service{3: {ID: 3, CompanyID: 10, Duration: 90}}},
		stubAssignments{performs: false},
		workingDay("10:00", "20:00"),
		utcCompany,
		noTimeOff,
	)

	_, err := svc.Book(context.Background(), futureBooking())

	var validationErr models.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидалась ValidationError, получено %v", err)
	}
}

func TestBookRejectsCrossCompanyParts(t *testing.T) {
	repo := &stubAppointmentRepo{}

	svc := NewAppointmentService(
		repo,
		stubClientLookup{client: models.Client{ID: 1, CompanyID: 99}},
		stubEmployeeLookup{employee: models.Employee{ID: 2, CompanyID: 10}},
		stubServiceLookup{byID: map[int]models.Service{3: {ID: 3, CompanyID: 10, Duration: 90}}},
		stubAssignments{performs: true},
		workingDay("10:00", "20:00"),
		utcCompany,
		noTimeOff,
	)

	_, err := svc.Book(context.Background(), futureBooking())

	var validationErr models.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидалась ValidationError, получено %v", err)
	}

	if repo.calls != 0 {
		t.Error("запись из разных компаний не должна сохраняться")
	}
}

func TestBookReportsMissingClient(t *testing.T) {
	repo := &stubAppointmentRepo{}

	svc := NewAppointmentService(
		repo,
		stubClientLookup{err: models.ErrNotFound},
		stubEmployeeLookup{employee: models.Employee{ID: 2, CompanyID: 10}},
		stubServiceLookup{byID: map[int]models.Service{3: {ID: 3, CompanyID: 10, Duration: 90}}},
		stubAssignments{performs: true},
		workingDay("10:00", "20:00"),
		utcCompany,
		noTimeOff,
	)

	_, err := svc.Book(context.Background(), futureBooking())

	var validationErr models.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидалась ValidationError, получено %v", err)
	}
}

func TestBookRejectsUnknownStatus(t *testing.T) {
	repo := &stubAppointmentRepo{}

	booking := futureBooking()
	booking.Status = "вроде бы"

	_, err := newAppointmentService(repo).Book(context.Background(), booking)

	var validationErr models.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидалась ValidationError, получено %v", err)
	}
}

func TestSetStatusRejectsUnknownStatus(t *testing.T) {
	err := newAppointmentService(&stubAppointmentRepo{}).SetStatus(context.Background(), 1, "готово")

	var validationErr models.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидалась ValidationError, получено %v", err)
	}
}

func TestCancelledAppointmentsDoNotBlockTheSlot(t *testing.T) {
	if models.AppointmentCancelled.Blocks() {
		t.Error("отменённая запись не должна занимать время мастера")
	}

	for _, status := range []models.AppointmentStatus{
		models.AppointmentPending,
		models.AppointmentConfirmed,
		models.AppointmentCompleted,
	} {
		if !status.Blocks() {
			t.Errorf("статус %q должен занимать время мастера", status)
		}
	}
}

func TestBookRejectsTimeOutsideWorkingHours(t *testing.T) {
	cases := map[string]time.Time{
		"до открытия":             slotsDate.Add(9 * time.Hour),
		"не успевает до закрытия": slotsDate.Add(19*time.Hour + 30*time.Minute),
		"ночью": slotsDate.Add(3 * time.Hour),
	}

	for name, startsAt := range cases {
		t.Run(name, func(t *testing.T) {
			repo := &stubAppointmentRepo{}

			booking := futureBooking()
			booking.StartsAt = startsAt

			_, err := newAppointmentService(repo).Book(context.Background(), booking)

			var validationErr models.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("ожидалась ValidationError, получено %v", err)
			}

			if repo.calls != 0 {
				t.Error("запись вне рабочего времени не должна сохраняться")
			}
		})
	}
}

func TestBookAcceptsTheLastSlotThatFits(t *testing.T) {
	repo := &stubAppointmentRepo{}

	booking := futureBooking()
	booking.StartsAt = slotsDate.Add(18*time.Hour + 30*time.Minute)

	if _, err := newAppointmentService(repo).Book(context.Background(), booking); err != nil {
		t.Fatalf("90-минутная услуга в 18:30 заканчивается ровно в 20:00, получено %v", err)
	}
}

func TestBookRejectsDayOff(t *testing.T) {
	repo := &stubAppointmentRepo{}

	svc := newAppointmentService(repo, func(s *AppointmentService) {
		s.schedule = stubSchedule{working: false}
	})

	_, err := svc.Book(context.Background(), futureBooking())

	var validationErr models.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидалась ValidationError, получено %v", err)
	}
}

func TestBookReadsWorkingHoursInTheCompanyTimezone(t *testing.T) {
	cases := map[string]struct {
		startsAt time.Time
		ok       bool
	}{
		"10:00 по Екатеринбургу":               {slotsDate.Add(5 * time.Hour), true},
		"20:30 по Екатеринбургу, 15:30 по UTC": {slotsDate.Add(15*time.Hour + 30*time.Minute), false},
		"09:00 по Екатеринбургу":               {slotsDate.Add(4 * time.Hour), false},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			repo := &stubAppointmentRepo{}
			svc := newAppointmentService(repo, func(s *AppointmentService) {
				s.companies = stubCompanyLookup{company: models.Company{ID: 10, Timezone: "Asia/Yekaterinburg"}}
			})

			booking := futureBooking()
			booking.StartsAt = tc.startsAt

			_, err := svc.Book(context.Background(), booking)
			if tc.ok && err != nil {
				t.Fatalf("запись должна пройти, получено %v", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("запись вне рабочего времени по местному поясу прошла")
			}
		})
	}
}

func existingAppointment(status models.AppointmentStatus) *models.Appointment {
	startsAt := slotsDate.Add(12 * time.Hour)
	return &models.Appointment{
		ID: 5, CompanyID: 10, ClientID: 1, EmployeeID: 2, ServiceID: 3,
		StartsAt: startsAt, EndsAt: startsAt.Add(90 * time.Minute),
		Status: status, Comment: "у окна",
	}
}

func TestRescheduleMovesKeepingDurationAndDetails(t *testing.T) {
	repo := &stubAppointmentRepo{existing: existingAppointment(models.AppointmentConfirmed)}

	newStart := slotsDate.Add(15 * time.Hour)
	moved, err := newAppointmentService(repo).Reschedule(context.Background(), 5, newStart, 0)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if !moved.StartsAt.Equal(newStart) || moved.EndsAt.Sub(moved.StartsAt) != 90*time.Minute {
		t.Errorf("перенесено на %v–%v", moved.StartsAt, moved.EndsAt)
	}
	if moved.Status != models.AppointmentConfirmed || moved.Comment != "у окна" || moved.ClientID != 1 {
		t.Errorf("перенос потерял детали записи: %+v", moved)
	}
	if repo.moves != 1 {
		t.Errorf("MoveIfFree вызван %d раз, ожидался 1", repo.moves)
	}
}

func TestRescheduleRejectsInactiveAppointments(t *testing.T) {
	for _, status := range []models.AppointmentStatus{models.AppointmentCancelled, models.AppointmentCompleted} {
		t.Run(string(status), func(t *testing.T) {
			repo := &stubAppointmentRepo{existing: existingAppointment(status)}

			_, err := newAppointmentService(repo).Reschedule(context.Background(), 5, slotsDate.Add(15*time.Hour), 0)

			var validationErr models.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("ожидалась ValidationError, получено %v", err)
			}
			if repo.moves != 0 {
				t.Error("неактивная запись не должна переноситься")
			}
		})
	}
}

func TestRescheduleRunsTheBookingChecks(t *testing.T) {
	repo := &stubAppointmentRepo{existing: existingAppointment(models.AppointmentPending)}

	_, err := newAppointmentService(repo).Reschedule(context.Background(), 5, slotsDate.Add(3*time.Hour), 0)

	var validationErr models.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("перенос на ночь должен отклоняться графиком, получено %v", err)
	}
	if repo.moves != 0 {
		t.Error("перенос вне рабочего времени не должен сохраняться")
	}
}

func TestRescheduleRejectsBusyTime(t *testing.T) {
	repo := &stubAppointmentRepo{existing: existingAppointment(models.AppointmentPending), overlap: true}

	_, err := newAppointmentService(repo).Reschedule(context.Background(), 5, slotsDate.Add(15*time.Hour), 0)

	var validationErr models.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидалась ValidationError, получено %v", err)
	}
}

func TestRescheduleCanChangeTheMaster(t *testing.T) {
	repo := &stubAppointmentRepo{existing: existingAppointment(models.AppointmentPending)}

	moved, err := newAppointmentService(repo).Reschedule(context.Background(), 5, slotsDate.Add(15*time.Hour), 2)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if moved.EmployeeID != 2 {
		t.Errorf("employee_id %d, ожидался 2", moved.EmployeeID)
	}
}

func TestRescheduleReportsMissingAppointment(t *testing.T) {
	_, err := newAppointmentService(&stubAppointmentRepo{}).Reschedule(context.Background(), 404, slotsDate.Add(15*time.Hour), 0)
	if !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("ожидалась models.ErrNotFound, получено %v", err)
	}
}

func TestBookRejectsTimeOff(t *testing.T) {
	repo := &stubAppointmentRepo{}
	svc := newAppointmentService(repo, func(s *AppointmentService) {
		s.timeOff = stubTimeOff{periods: []models.TimeOff{{
			StartsAt: slotsDate.Add(12 * time.Hour),
			EndsAt:   slotsDate.Add(13 * time.Hour),
			Reason:   "больничный",
		}}}
	})

	_, err := svc.Book(context.Background(), futureBooking())

	var validationErr models.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидалась ValidationError, получено %v", err)
	}
	if repo.calls != 0 {
		t.Error("запись на время отгула не должна сохраняться")
	}
}

func TestBookRejectsTheBreak(t *testing.T) {
	repo := &stubAppointmentRepo{}
	svc := newAppointmentService(repo, func(s *AppointmentService) {
		s.schedule = workingDayWithBreak("10:00", "20:00", "13:00", "14:00")
	})

	_, err := svc.Book(context.Background(), futureBooking())

	var validationErr models.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("90 минут с 12:00 задевают перерыв 13:00–14:00, получено %v", err)
	}
	if repo.calls != 0 {
		t.Error("запись на перерыв не должна сохраняться")
	}
}

func TestBookAroundTheBreak(t *testing.T) {
	repo := &stubAppointmentRepo{}
	svc := newAppointmentService(repo, func(s *AppointmentService) {
		s.schedule = workingDayWithBreak("10:00", "20:00", "13:30", "14:00")
	})

	if _, err := svc.Book(context.Background(), futureBooking()); err != nil {
		t.Fatalf("12:00–13:30 заканчивается ровно к перерыву, получено %v", err)
	}
}

func TestSetStatusFollowsTheTransitionTable(t *testing.T) {
	cases := []struct {
		from, to models.AppointmentStatus
		ok       bool
	}{
		{models.AppointmentPending, models.AppointmentConfirmed, true},
		{models.AppointmentPending, models.AppointmentCancelled, true},
		{models.AppointmentConfirmed, models.AppointmentCancelled, true},
		{models.AppointmentConfirmed, models.AppointmentConfirmed, true},
		{models.AppointmentConfirmed, models.AppointmentPending, false},
		{models.AppointmentCancelled, models.AppointmentConfirmed, false},
		{models.AppointmentCancelled, models.AppointmentPending, false},
		{models.AppointmentCompleted, models.AppointmentCancelled, false},
		{models.AppointmentCompleted, models.AppointmentPending, false},
	}

	for _, tc := range cases {
		t.Run(string(tc.from)+"→"+string(tc.to), func(t *testing.T) {
			repo := &stubAppointmentRepo{existing: existingAppointment(tc.from)}

			err := newAppointmentService(repo).SetStatus(context.Background(), 5, tc.to)

			if tc.ok {
				if err != nil {
					t.Fatalf("переход должен быть разрешён, получено %v", err)
				}
				if len(repo.statusUpdates) != 1 {
					t.Error("разрешённый переход не дошёл до репозитория")
				}
				return
			}

			var validationErr models.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("ожидалась ValidationError, получено %v", err)
			}
			if len(repo.statusUpdates) != 0 {
				t.Error("запрещённый переход не должен сохраняться")
			}
		})
	}
}

func TestSetStatusCannotCompleteAFutureAppointment(t *testing.T) {
	repo := &stubAppointmentRepo{existing: existingAppointment(models.AppointmentConfirmed)}

	err := newAppointmentService(repo).SetStatus(context.Background(), 5, models.AppointmentCompleted)

	var validationErr models.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("ожидалась ValidationError, получено %v", err)
	}
}

func TestSetStatusCompletesAStartedAppointment(t *testing.T) {
	repo := &stubAppointmentRepo{existing: existingAppointment(models.AppointmentConfirmed)}
	svc := newAppointmentService(repo, func(s *AppointmentService) {
		s.now = func() time.Time { return slotsDate.Add(13 * time.Hour) }
	})

	if err := svc.SetStatus(context.Background(), 5, models.AppointmentCompleted); err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
}

func TestSetStatusReportsMissingAppointment(t *testing.T) {
	err := newAppointmentService(&stubAppointmentRepo{}).SetStatus(context.Background(), 404, models.AppointmentConfirmed)
	if !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("ожидалась models.ErrNotFound, получено %v", err)
	}
}

func TestBookRefusesFinalStatuses(t *testing.T) {
	for _, status := range []models.AppointmentStatus{models.AppointmentCancelled, models.AppointmentCompleted} {
		t.Run(string(status), func(t *testing.T) {
			repo := &stubAppointmentRepo{}

			booking := futureBooking()
			booking.Status = status

			_, err := newAppointmentService(repo).Book(context.Background(), booking)

			var validationErr models.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("ожидалась ValidationError, получено %v", err)
			}
			if repo.calls != 0 {
				t.Error("запись с конечным статусом не должна создаваться")
			}
		})
	}
}

func TestBookAcceptsConfirmed(t *testing.T) {
	repo := &stubAppointmentRepo{}

	booking := futureBooking()
	booking.Status = models.AppointmentConfirmed

	if _, err := newAppointmentService(repo).Book(context.Background(), booking); err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
}

func TestBookSnapshotsTheServicePrice(t *testing.T) {
	repo := &stubAppointmentRepo{}
	svc := newAppointmentService(repo, func(s *AppointmentService) {
		s.services = stubServiceLookup{byID: map[int]models.Service{
			3: {ID: 3, CompanyID: 10, Duration: 90, Price: 2500},
		}}
	})

	booking := futureBooking()
	booking.Price = 1

	if _, err := svc.Book(context.Background(), booking); err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if repo.created.Price != 2500 {
		t.Errorf("цена записи %v, ожидалась 2500 из прайса — цену из тела запроса брать нельзя", repo.created.Price)
	}
}

func TestRescheduleKeepsTheAgreedPrice(t *testing.T) {
	existing := existingAppointment(models.AppointmentConfirmed)
	existing.Price = 900

	repo := &stubAppointmentRepo{existing: existing}
	svc := newAppointmentService(repo, func(s *AppointmentService) {
		s.services = stubServiceLookup{byID: map[int]models.Service{
			3: {ID: 3, CompanyID: 10, Duration: 90, Price: 2500},
		}}
	})

	moved, err := svc.Reschedule(context.Background(), 5, slotsDate.Add(15*time.Hour), 0)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if moved.Price != 900 {
		t.Errorf("после переноса цена %v, ожидалась прежняя 900", moved.Price)
	}
}

func TestNoShowFollowsTheSameRulesAsCompletion(t *testing.T) {
	started := func(s *AppointmentService) {
		s.now = func() time.Time { return slotsDate.Add(13 * time.Hour) }
	}

	t.Run("после начала", func(t *testing.T) {
		repo := &stubAppointmentRepo{existing: existingAppointment(models.AppointmentConfirmed)}
		if err := newAppointmentService(repo, started).SetStatus(context.Background(), 5, models.AppointmentNoShow); err != nil {
			t.Fatalf("неявку после начала отметить можно, получено %v", err)
		}
	})

	t.Run("до начала", func(t *testing.T) {
		repo := &stubAppointmentRepo{existing: existingAppointment(models.AppointmentConfirmed)}
		err := newAppointmentService(repo).SetStatus(context.Background(), 5, models.AppointmentNoShow)

		var validationErr models.ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("неявку до начала отмечать нельзя, получено %v", err)
		}
	})

	t.Run("из неявки обратно", func(t *testing.T) {
		repo := &stubAppointmentRepo{existing: existingAppointment(models.AppointmentNoShow)}
		err := newAppointmentService(repo, started).SetStatus(context.Background(), 5, models.AppointmentCompleted)

		var validationErr models.ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("неявка — конечный статус, получено %v", err)
		}
	})
}

func TestRescheduleRejectsNoShow(t *testing.T) {
	repo := &stubAppointmentRepo{existing: existingAppointment(models.AppointmentNoShow)}

	_, err := newAppointmentService(repo).Reschedule(context.Background(), 5, slotsDate.Add(15*time.Hour), 0)

	var validationErr models.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("неявку переносить нельзя, получено %v", err)
	}
	if repo.moves != 0 {
		t.Error("неявка не должна переноситься")
	}
}

func TestGetClientStatsReportsMissingClient(t *testing.T) {
	svc := newAppointmentService(&stubAppointmentRepo{}, func(s *AppointmentService) {
		s.clients = stubClientLookup{err: models.ErrNotFound}
	})

	if _, err := svc.GetClientStats(context.Background(), 404); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("ожидалась models.ErrNotFound, получено %v", err)
	}
}

func TestBookRejectsNonpositiveRelationsBeforeLookup(t *testing.T) {
	for _, field := range []string{"client", "employee", "service"} {
		for _, id := range []int{0, -1} {
			candidate := futureBooking()
			switch field {
			case "client":
				candidate.ClientID = id
			case "employee":
				candidate.EmployeeID = id
			case "service":
				candidate.ServiceID = id
			}
			repo := &stubAppointmentRepo{}
			_, err := newAppointmentService(repo).Book(context.Background(), candidate)
			assertValidation(t, err)
			if repo.calls != 0 {
				t.Fatal("invalid booking was stored")
			}
		}
	}
}

func TestRescheduleRejectsNegativeEmployeeBeforeLookup(t *testing.T) {
	_, err := (&AppointmentService{}).Reschedule(context.Background(), 1, slotsDate, -1)
	assertValidation(t, err)
}
