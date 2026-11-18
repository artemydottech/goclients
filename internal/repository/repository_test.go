package repository

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/artemydottech/goclients/internal/models"
	_ "github.com/mattn/go-sqlite3"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if err := Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	return db
}

func TestUserRepositoryRoundTrip(t *testing.T) {
	repo := NewUserRepository(newTestDB(t))

	want := models.User{Name: "Daniil", Surname: "Dubov", Username: "daniil", Avatar: "a.png"}

	id, err := repo.Create(context.Background(), want)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	user, err := repo.GetUserById(context.Background(), int(id))
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	want.ID = int(id)
	if user != want {
		t.Errorf("got %+v, want %+v", user, want)
	}

	all, err := repo.GetAllUsers(context.Background())
	if err != nil {
		t.Fatalf("get all: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("got %d users, want 1", len(all))
	}

	if err := repo.DeleteUserById(context.Background(), int(id)); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := repo.DeleteUserById(context.Background(), int(id)); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("second delete: got %v, want models.ErrNotFound", err)
	}
}

func TestUserRepositoryMissingUser(t *testing.T) {
	repo := NewUserRepository(newTestDB(t))

	if _, err := repo.GetUserById(context.Background(), 404); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("got %v, want models.ErrNotFound", err)
	}
}

func TestCompanyRepositoryKeepsSocials(t *testing.T) {
	repo := NewCompanyRepository(newTestDB(t))

	id, err := repo.Create(context.Background(), models.Company{
		Name:    "Rusholding",
		Address: "Екатеринбург",
		Socials: models.Socials{models.SocialTelegram: "@rusholding"},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	company, err := repo.GetCompanyById(context.Background(), int(id))
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got := company.Socials[models.SocialTelegram]; got != "@rusholding" {
		t.Errorf("telegram = %q", got)
	}

	all, err := repo.GetAllCompanies(context.Background(), models.Page{})
	if err != nil {
		t.Fatalf("get all: %v", err)
	}
	if len(all) != 1 || all[0].Socials[models.SocialTelegram] != "@rusholding" {
		t.Errorf("got %+v", all)
	}
}

func TestDeletingACompanyRemovesItsEmployees(t *testing.T) {
	db := newTestDB(t)
	companies := NewCompanyRepository(db)
	employees := NewEmployeeRepository(db)

	companyID, err := companies.Create(context.Background(), models.Company{Name: "Rusholding"})
	if err != nil {
		t.Fatalf("create company: %v", err)
	}

	if _, err := employees.Create(context.Background(), models.Employee{
		CompanyID: int(companyID),
		Name:      "Daniil",
		Surname:   "Dubov",
	}); err != nil {
		t.Fatalf("create employee: %v", err)
	}

	if err := companies.DeleteCompanyById(context.Background(), int(companyID)); err != nil {
		t.Fatalf("delete company: %v", err)
	}

	left, err := employees.GetAllEmployees(context.Background(), models.Page{})
	if err != nil {
		t.Fatalf("get employees: %v", err)
	}
	if len(left) != 0 {
		t.Errorf("company gone but %d employees left behind", len(left))
	}
}

func TestMigrateAddsTheNewUserColumnsToAnOldDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")

	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT)`); err != nil {
		t.Fatalf("old schema: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO users (name) VALUES ('Daniil')`); err != nil {
		t.Fatalf("seed: %v", err)
	}

	if err := Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	users, err := NewUserRepository(db).GetAllUsers(context.Background())
	if err != nil {
		t.Fatalf("read after migrate: %v", err)
	}
	if len(users) != 1 || users[0].Name != "Daniil" || users[0].Surname != "" {
		t.Errorf("got %+v", users)
	}

	if err := Migrate(context.Background(), db); err != nil {
		t.Errorf("second migrate: %v", err)
	}
}

func TestServiceRepositoryRoundTrip(t *testing.T) {
	db := newTestDB(t)
	companies := NewCompanyRepository(db)
	services := NewServiceRepository(db)

	companyID, err := companies.Create(context.Background(), models.Company{Name: "Ромашка"})
	if err != nil {
		t.Fatalf("create company: %v", err)
	}

	want := models.Service{
		CompanyID:   int(companyID),
		Name:        "Стрижка",
		Description: "Мужская",
		Duration:    45,
		Price:       1500,
	}

	id, err := services.Create(context.Background(), want)
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	got, err := services.GetServiceById(context.Background(), int(id))
	if err != nil {
		t.Fatalf("get service: %v", err)
	}

	want.ID = int(id)
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}

	byCompany, err := services.GetServicesByCompany(context.Background(), int(companyID), models.Page{})
	if err != nil {
		t.Fatalf("get by company: %v", err)
	}
	if len(byCompany) != 1 {
		t.Fatalf("услуг компании: %d, ожидалась 1", len(byCompany))
	}

	other, err := services.GetServicesByCompany(context.Background(), int(companyID)+1000, models.Page{})
	if err != nil {
		t.Fatalf("get by unknown company: %v", err)
	}
	if len(other) != 0 {
		t.Errorf("чужая компания вернула %d услуг", len(other))
	}
}

func TestServicesGoAwayWithTheirCompany(t *testing.T) {
	db := newTestDB(t)
	companies := NewCompanyRepository(db)
	services := NewServiceRepository(db)

	companyID, err := companies.Create(context.Background(), models.Company{Name: "Ромашка"})
	if err != nil {
		t.Fatalf("create company: %v", err)
	}

	serviceID, err := services.Create(context.Background(), models.Service{
		CompanyID: int(companyID), Name: "Стрижка", Duration: 45,
	})
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	if err := companies.DeleteCompanyById(context.Background(), int(companyID)); err != nil {
		t.Fatalf("delete company: %v", err)
	}

	if _, err := services.GetServiceById(context.Background(), int(serviceID)); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("услуга пережила удаление компании: %v", err)
	}
}

func TestAssignmentRepositoryReplacesTheWholeSet(t *testing.T) {
	db := newTestDB(t)
	companies := NewCompanyRepository(db)
	employees := NewEmployeeRepository(db)
	services := NewServiceRepository(db)
	assignments := NewAssignmentRepository(db)

	companyID, err := companies.Create(context.Background(), models.Company{Name: "Ромашка"})
	if err != nil {
		t.Fatalf("create company: %v", err)
	}

	employeeID, err := employees.Create(context.Background(), models.Employee{
		CompanyID: int(companyID), Name: "Анна", Surname: "Иванова",
	})
	if err != nil {
		t.Fatalf("create employee: %v", err)
	}

	first, err := services.Create(context.Background(), models.Service{
		CompanyID: int(companyID), Name: "Стрижка", Duration: 45,
	})
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	second, err := services.Create(context.Background(), models.Service{
		CompanyID: int(companyID), Name: "Окрашивание", Duration: 120,
	})
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	if err := assignments.SetEmployeeServices(context.Background(), int(employeeID), []int{int(first), int(second)}); err != nil {
		t.Fatalf("set services: %v", err)
	}

	got, err := assignments.GetServicesByEmployee(context.Background(), int(employeeID))
	if err != nil {
		t.Fatalf("get services: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("услуг сотрудника: %d, ожидалось 2", len(got))
	}

	if err := assignments.SetEmployeeServices(context.Background(), int(employeeID), []int{int(second)}); err != nil {
		t.Fatalf("replace services: %v", err)
	}

	got, err = assignments.GetServicesByEmployee(context.Background(), int(employeeID))
	if err != nil {
		t.Fatalf("get services: %v", err)
	}
	if len(got) != 1 || got[0].ID != int(second) {
		t.Fatalf("после замены получено %+v", got)
	}

	masters, err := assignments.GetEmployeesByService(context.Background(), int(second))
	if err != nil {
		t.Fatalf("get employees: %v", err)
	}
	if len(masters) != 1 || masters[0].ID != int(employeeID) {
		t.Fatalf("мастера услуги: %+v", masters)
	}

	performs, err := assignments.EmployeePerformsService(context.Background(), int(employeeID), int(first))
	if err != nil {
		t.Fatalf("performs: %v", err)
	}
	if performs {
		t.Error("снятая услуга всё ещё числится за сотрудником")
	}
}

func TestAssignmentsGoAwayWithTheService(t *testing.T) {
	db := newTestDB(t)
	companies := NewCompanyRepository(db)
	employees := NewEmployeeRepository(db)
	services := NewServiceRepository(db)
	assignments := NewAssignmentRepository(db)

	companyID, err := companies.Create(context.Background(), models.Company{Name: "Ромашка"})
	if err != nil {
		t.Fatalf("create company: %v", err)
	}

	employeeID, err := employees.Create(context.Background(), models.Employee{
		CompanyID: int(companyID), Name: "Анна", Surname: "Иванова",
	})
	if err != nil {
		t.Fatalf("create employee: %v", err)
	}

	serviceID, err := services.Create(context.Background(), models.Service{
		CompanyID: int(companyID), Name: "Стрижка", Duration: 45,
	})
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	if err := assignments.SetEmployeeServices(context.Background(), int(employeeID), []int{int(serviceID)}); err != nil {
		t.Fatalf("set services: %v", err)
	}

	if err := services.DeleteServiceById(context.Background(), int(serviceID)); err != nil {
		t.Fatalf("delete service: %v", err)
	}

	got, err := assignments.GetServicesByEmployee(context.Background(), int(employeeID))
	if err != nil {
		t.Fatalf("get services: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("связка пережила удаление услуги: %+v", got)
	}
}

func bookingFixture(t *testing.T, db *sql.DB) (companyID, employeeID, serviceID, clientID int) {
	t.Helper()

	company, err := NewCompanyRepository(db).Create(context.Background(), models.Company{Name: "Ромашка"})
	if err != nil {
		t.Fatalf("create company: %v", err)
	}

	employee, err := NewEmployeeRepository(db).Create(context.Background(), models.Employee{
		CompanyID: int(company), Name: "Анна", Surname: "Иванова",
	})
	if err != nil {
		t.Fatalf("create employee: %v", err)
	}

	service, err := NewServiceRepository(db).Create(context.Background(), models.Service{
		CompanyID: int(company), Name: "Стрижка", Duration: 60,
	})
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	client, err := NewClientRepository(db).Create(context.Background(), models.Client{
		CompanyID: int(company), Name: "Пётр", Phone: "79991234567",
	})
	if err != nil {
		t.Fatalf("create client: %v", err)
	}

	return int(company), int(employee), int(service), int(client)
}

func TestAppointmentRepositoryRoundTrip(t *testing.T) {
	db := newTestDB(t)
	companyID, employeeID, serviceID, clientID := bookingFixture(t, db)
	repo := NewAppointmentRepository(db)

	startsAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	want := models.Appointment{
		CompanyID:  companyID,
		ClientID:   clientID,
		EmployeeID: employeeID,
		ServiceID:  serviceID,
		StartsAt:   startsAt,
		EndsAt:     startsAt.Add(time.Hour),
		Status:     models.AppointmentPending,
		Comment:    "первый визит",
	}

	id, err := repo.Create(context.Background(), want)
	if err != nil {
		t.Fatalf("create appointment: %v", err)
	}

	got, err := repo.GetAppointmentById(context.Background(), int(id))
	if err != nil {
		t.Fatalf("get appointment: %v", err)
	}

	want.ID = int(id)
	if !got.StartsAt.Equal(want.StartsAt) || !got.EndsAt.Equal(want.EndsAt) {
		t.Errorf("время не сходится: %v–%v против %v–%v", got.StartsAt, got.EndsAt, want.StartsAt, want.EndsAt)
	}
	if got.Status != want.Status || got.Comment != want.Comment {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestHasOverlapTreatsTouchingIntervalsAsFree(t *testing.T) {
	db := newTestDB(t)
	companyID, employeeID, serviceID, clientID := bookingFixture(t, db)
	repo := NewAppointmentRepository(db)

	startsAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	if _, err := repo.Create(context.Background(), models.Appointment{
		CompanyID: companyID, ClientID: clientID, EmployeeID: employeeID, ServiceID: serviceID,
		StartsAt: startsAt, EndsAt: startsAt.Add(time.Hour), Status: models.AppointmentConfirmed,
	}); err != nil {
		t.Fatalf("create appointment: %v", err)
	}

	cases := map[string]struct {
		from, to time.Time
		want     bool
	}{
		"впритык после":  {startsAt.Add(time.Hour), startsAt.Add(2 * time.Hour), false},
		"впритык до":     {startsAt.Add(-time.Hour), startsAt, false},
		"внахлёст":       {startsAt.Add(30 * time.Minute), startsAt.Add(90 * time.Minute), true},
		"целиком внутри": {startsAt.Add(10 * time.Minute), startsAt.Add(20 * time.Minute), true},
		"накрывает":      {startsAt.Add(-time.Hour), startsAt.Add(2 * time.Hour), true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			busy, err := repo.HasOverlap(context.Background(), employeeID, tc.from, tc.to)
			if err != nil {
				t.Fatalf("overlap: %v", err)
			}
			if busy != tc.want {
				t.Errorf("HasOverlap = %v, ожидалось %v", busy, tc.want)
			}
		})
	}
}

func TestCancelledAppointmentFreesTheSlot(t *testing.T) {
	db := newTestDB(t)
	companyID, employeeID, serviceID, clientID := bookingFixture(t, db)
	repo := NewAppointmentRepository(db)

	startsAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	id, err := repo.Create(context.Background(), models.Appointment{
		CompanyID: companyID, ClientID: clientID, EmployeeID: employeeID, ServiceID: serviceID,
		StartsAt: startsAt, EndsAt: startsAt.Add(time.Hour), Status: models.AppointmentConfirmed,
	})
	if err != nil {
		t.Fatalf("create appointment: %v", err)
	}

	busy, err := repo.HasOverlap(context.Background(), employeeID, startsAt, startsAt.Add(time.Hour))
	if err != nil {
		t.Fatalf("overlap: %v", err)
	}
	if !busy {
		t.Fatal("подтверждённая запись должна занимать слот")
	}

	if err := repo.UpdateStatus(context.Background(), int(id), models.AppointmentCancelled); err != nil {
		t.Fatalf("update status: %v", err)
	}

	busy, err = repo.HasOverlap(context.Background(), employeeID, startsAt, startsAt.Add(time.Hour))
	if err != nil {
		t.Fatalf("overlap: %v", err)
	}
	if busy {
		t.Error("после отмены слот должен освободиться")
	}
}

func TestAppointmentsGoAwayWithTheClient(t *testing.T) {
	db := newTestDB(t)
	companyID, employeeID, serviceID, clientID := bookingFixture(t, db)
	repo := NewAppointmentRepository(db)

	startsAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	id, err := repo.Create(context.Background(), models.Appointment{
		CompanyID: companyID, ClientID: clientID, EmployeeID: employeeID, ServiceID: serviceID,
		StartsAt: startsAt, EndsAt: startsAt.Add(time.Hour), Status: models.AppointmentPending,
	})
	if err != nil {
		t.Fatalf("create appointment: %v", err)
	}

	if err := NewClientRepository(db).DeleteClientById(context.Background(), clientID); err != nil {
		t.Fatalf("delete client: %v", err)
	}

	if _, err := repo.GetAppointmentById(context.Background(), int(id)); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("запись пережила удаление клиента: %v", err)
	}
}

func TestCreateIfFreeLetsOnlyOneConcurrentBookingThrough(t *testing.T) {
	db := newTestDB(t)
	companyID, employeeID, serviceID, clientID := bookingFixture(t, db)
	repo := NewAppointmentRepository(db)

	startsAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	booking := models.Appointment{
		CompanyID: companyID, ClientID: clientID, EmployeeID: employeeID, ServiceID: serviceID,
		StartsAt: startsAt, EndsAt: startsAt.Add(time.Hour), Status: models.AppointmentPending,
	}

	const attempts = 20

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		created int
	)

	for range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()

			_, busy, err := repo.CreateIfFree(context.Background(), booking)
			if err != nil {
				t.Errorf("create if free: %v", err)
				return
			}
			if !busy {
				mu.Lock()
				created++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if created != 1 {
		t.Fatalf("на один слот создано %d записей, ожидалась 1", created)
	}

	all, err := repo.GetAllAppointments(context.Background(), models.Page{})
	if err != nil {
		t.Fatalf("get all: %v", err)
	}
	if len(all) != 1 {
		t.Errorf("в базе %d записей, ожидалась 1", len(all))
	}
}

func TestCompanyRepositoryKeepsTimezone(t *testing.T) {
	repo := NewCompanyRepository(newTestDB(t))

	id, err := repo.Create(context.Background(), models.Company{Name: "Ромашка", Timezone: "Asia/Yekaterinburg"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	company, err := repo.GetCompanyById(context.Background(), int(id))
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if company.Timezone != "Asia/Yekaterinburg" {
		t.Errorf("timezone %q, ожидался Asia/Yekaterinburg", company.Timezone)
	}
}

func TestMigrateAddsTimezoneToAnOldCompaniesTable(t *testing.T) {
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if _, err := db.Exec(`CREATE TABLE companies (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        address TEXT, geolocation TEXT, schedule TEXT, site TEXT, socials TEXT, logo TEXT
    )`); err != nil {
		t.Fatalf("old schema: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO companies (name, address, geolocation, schedule, site, socials, logo)
        VALUES ('Старая', '', '', '', '', 'null', '')`); err != nil {
		t.Fatalf("seed: %v", err)
	}

	if err := Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	company, err := NewCompanyRepository(db).GetCompanyById(context.Background(), 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if company.Timezone != "UTC" {
		t.Errorf("старой компании достался пояс %q, ожидался UTC", company.Timezone)
	}
}

func TestMoveIfFreeIgnoresTheAppointmentBeingMoved(t *testing.T) {
	db := newTestDB(t)
	companyID, employeeID, serviceID, clientID := bookingFixture(t, db)
	repo := NewAppointmentRepository(db)

	startsAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	base := models.Appointment{
		CompanyID: companyID, ClientID: clientID, EmployeeID: employeeID, ServiceID: serviceID,
		Status: models.AppointmentConfirmed,
	}

	own := base
	own.StartsAt, own.EndsAt = startsAt, startsAt.Add(time.Hour)
	ownID, err := repo.Create(context.Background(), own)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	other := base
	other.StartsAt, other.EndsAt = startsAt.Add(2*time.Hour), startsAt.Add(3*time.Hour)
	if _, err := repo.Create(context.Background(), other); err != nil {
		t.Fatalf("create: %v", err)
	}

	shifted := own
	shifted.StartsAt, shifted.EndsAt = startsAt.Add(30*time.Minute), startsAt.Add(90*time.Minute)
	busy, err := repo.MoveIfFree(context.Background(), int(ownID), shifted)
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	if busy {
		t.Fatal("сдвиг внутри собственного интервала посчитан конфликтом")
	}

	got, err := repo.GetAppointmentById(context.Background(), int(ownID))
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !got.StartsAt.Equal(shifted.StartsAt) {
		t.Errorf("запись осталась на %v", got.StartsAt)
	}

	clash := own
	clash.StartsAt, clash.EndsAt = startsAt.Add(150*time.Minute), startsAt.Add(210*time.Minute)
	busy, err = repo.MoveIfFree(context.Background(), int(ownID), clash)
	if err != nil {
		t.Fatalf("move: %v", err)
	}
	if !busy {
		t.Error("перенос на чужую запись должен отклоняться")
	}

	free := own
	free.StartsAt, free.EndsAt = startsAt.Add(5*time.Hour), startsAt.Add(6*time.Hour)
	if _, err := repo.MoveIfFree(context.Background(), 9999, free); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("перенос несуществующей записи: %v", err)
	}
}

func TestTimeOffRepositoryRangeLookup(t *testing.T) {
	db := newTestDB(t)
	_, employeeID, _, _ := bookingFixture(t, db)
	repo := NewTimeOffRepository(db)

	startsAt := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	id, err := repo.Create(context.Background(), models.TimeOff{
		EmployeeID: employeeID,
		StartsAt:   startsAt,
		EndsAt:     startsAt.AddDate(0, 0, 7),
		Reason:     "отпуск",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	all, err := repo.GetTimeOffByEmployee(context.Background(), employeeID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(all) != 1 || all[0].Reason != "отпуск" || !all[0].StartsAt.Equal(startsAt) {
		t.Fatalf("получено %+v", all)
	}

	inside, err := repo.GetTimeOffInRange(context.Background(), employeeID, startsAt.AddDate(0, 0, 3), startsAt.AddDate(0, 0, 4))
	if err != nil {
		t.Fatalf("range: %v", err)
	}
	if len(inside) != 1 {
		t.Errorf("день внутри отпуска не нашёл период: %+v", inside)
	}

	after, err := repo.GetTimeOffInRange(context.Background(), employeeID, startsAt.AddDate(0, 0, 7), startsAt.AddDate(0, 0, 8))
	if err != nil {
		t.Fatalf("range: %v", err)
	}
	if len(after) != 0 {
		t.Errorf("день сразу после отпуска попал в период: %+v", after)
	}

	if err := repo.DeleteTimeOffById(context.Background(), int(id)); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := repo.DeleteTimeOffById(context.Background(), int(id)); !errors.Is(err, models.ErrNotFound) {
		t.Errorf("повторное удаление: %v", err)
	}
}

func TestScheduleRepositoryKeepsTheBreak(t *testing.T) {
	db := newTestDB(t)
	_, employeeID, _, _ := bookingFixture(t, db)
	repo := NewScheduleRepository(db)

	want := models.WorkingDay{
		EmployeeID: employeeID, Weekday: 2, StartsAt: "10:00", EndsAt: "20:00",
		BreakStartsAt: "13:00", BreakEndsAt: "14:00",
	}

	if err := repo.SetEmployeeSchedule(context.Background(), employeeID, []models.WorkingDay{want}); err != nil {
		t.Fatalf("set: %v", err)
	}

	got, err := repo.GetWorkingDay(context.Background(), employeeID, 2)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestAppointmentRepositoryKeepsThePrice(t *testing.T) {
	db := newTestDB(t)
	companyID, employeeID, serviceID, clientID := bookingFixture(t, db)
	repo := NewAppointmentRepository(db)

	startsAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	id, err := repo.Create(context.Background(), models.Appointment{
		CompanyID: companyID, ClientID: clientID, EmployeeID: employeeID, ServiceID: serviceID,
		StartsAt: startsAt, EndsAt: startsAt.Add(time.Hour), Status: models.AppointmentPending,
		Price: 1750.5,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := repo.GetAppointmentById(context.Background(), int(id))
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Price != 1750.5 {
		t.Errorf("price %v, ожидалось 1750.5", got.Price)
	}
}

func TestMigrateAddsPriceToOldAppointments(t *testing.T) {
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if _, err := db.Exec(`CREATE TABLE appointments (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        company_id INTEGER NOT NULL, client_id INTEGER NOT NULL,
        employee_id INTEGER NOT NULL, service_id INTEGER NOT NULL,
        starts_at TEXT NOT NULL, ends_at TEXT NOT NULL,
        status TEXT NOT NULL, comment TEXT NOT NULL DEFAULT ''
    )`); err != nil {
		t.Fatalf("old schema: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO appointments
        (company_id, client_id, employee_id, service_id, starts_at, ends_at, status)
        VALUES (1, 1, 1, 1, '2026-10-01T10:00:00Z', '2026-10-01T11:00:00Z', 'completed')`); err != nil {
		t.Fatalf("seed: %v", err)
	}

	if err := Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	got, err := NewAppointmentRepository(db).GetAppointmentById(context.Background(), 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Price != 0 {
		t.Errorf("старой записи досталась цена %v, ожидался 0", got.Price)
	}
}

func TestClientStatsAggregatesTheHistory(t *testing.T) {
	db := newTestDB(t)
	companyID, employeeID, serviceID, clientID := bookingFixture(t, db)
	repo := NewAppointmentRepository(db)

	now := time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)
	add := func(daysFromNow int, status models.AppointmentStatus, price float64) {
		t.Helper()
		startsAt := now.AddDate(0, 0, daysFromNow)
		if _, err := repo.Create(context.Background(), models.Appointment{
			CompanyID: companyID, ClientID: clientID, EmployeeID: employeeID, ServiceID: serviceID,
			StartsAt: startsAt, EndsAt: startsAt.Add(time.Hour), Status: status, Price: price,
		}); err != nil {
			t.Fatalf("create: %v", err)
		}
	}

	add(-30, models.AppointmentCompleted, 1500)
	add(-10, models.AppointmentCompleted, 2000)
	add(-5, models.AppointmentNoShow, 1800)
	add(-3, models.AppointmentCancelled, 1800)
	add(2, models.AppointmentConfirmed, 2200)
	add(9, models.AppointmentPending, 2200)
	add(4, models.AppointmentCancelled, 2200)

	stats, err := repo.GetClientStats(context.Background(), clientID, now)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}

	if stats.Appointments != 7 || stats.CompletedVisits != 2 || stats.NoShows != 1 ||
		stats.Cancelled != 2 || stats.Upcoming != 2 {
		t.Errorf("счётчики: %+v", stats)
	}
	if stats.TotalSpent != 3500 {
		t.Errorf("потрачено %v, ожидалось 3500 — неявки и отмены не оплачены", stats.TotalSpent)
	}
	if stats.LastVisitAt == nil || !stats.LastVisitAt.Equal(now.AddDate(0, 0, -10)) {
		t.Errorf("последний визит %v, ожидалось %v", stats.LastVisitAt, now.AddDate(0, 0, -10))
	}
	if stats.NextVisitAt == nil || !stats.NextVisitAt.Equal(now.AddDate(0, 0, 2)) {
		t.Errorf("следующий визит %v, ожидалось %v", stats.NextVisitAt, now.AddDate(0, 0, 2))
	}
}

func TestClientStatsForANewClient(t *testing.T) {
	db := newTestDB(t)
	_, _, _, clientID := bookingFixture(t, db)

	stats, err := NewAppointmentRepository(db).GetClientStats(context.Background(), clientID, time.Now())
	if err != nil {
		t.Fatalf("stats: %v", err)
	}

	if stats.Appointments != 0 || stats.TotalSpent != 0 || stats.LastVisitAt != nil || stats.NextVisitAt != nil {
		t.Errorf("у клиента без записей получено %+v", stats)
	}
}

func TestCompanyRepositoryUpdateReplacesTheFields(t *testing.T) {
	repo := NewCompanyRepository(newTestDB(t))
	ctx := context.Background()

	id, err := repo.Create(ctx, models.Company{Name: "Old", Address: "Moscow", Timezone: "UTC"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	err = repo.UpdateCompany(ctx, models.Company{
		ID:       int(id),
		Name:     "New",
		Timezone: "Asia/Yekaterinburg",
		Socials:  models.Socials{models.SocialVK: "club1"},
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	got, err := repo.GetCompanyById(ctx, int(id))
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "New" || got.Address != "" || got.Timezone != "Asia/Yekaterinburg" {
		t.Errorf("got %+v", got)
	}
	if got.Socials[models.SocialVK] != "club1" {
		t.Errorf("socials = %v", got.Socials)
	}
}

func TestCompanyRepositoryUpdateMissingCompany(t *testing.T) {
	repo := NewCompanyRepository(newTestDB(t))

	err := repo.UpdateCompany(context.Background(), models.Company{ID: 404, Name: "Ghost", Timezone: "UTC"})

	if !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("got %v, want models.ErrNotFound", err)
	}
}

func TestEmployeeRepositoryUpdateKeepsTheCompany(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	companyID, err := NewCompanyRepository(db).Create(ctx, models.Company{Name: "Romashka", Timezone: "UTC"})
	if err != nil {
		t.Fatalf("create company: %v", err)
	}

	repo := NewEmployeeRepository(db)
	id, err := repo.Create(ctx, models.Employee{CompanyID: int(companyID), Name: "Anna", Surname: "Ivanova"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	err = repo.UpdateEmployee(ctx, models.Employee{
		ID: int(id), CompanyID: 999, Name: "Maria", Surname: "Petrova", Position: "Senior stylist",
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	got, err := repo.GetEmployeeById(ctx, int(id))
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "Maria" || got.Position != "Senior stylist" {
		t.Errorf("got %+v", got)
	}
	if got.CompanyID != int(companyID) {
		t.Errorf("company changed to %d, an update must not move the employee", got.CompanyID)
	}
}

func TestEmployeeRepositoryUpdateMissingEmployee(t *testing.T) {
	repo := NewEmployeeRepository(newTestDB(t))

	err := repo.UpdateEmployee(context.Background(), models.Employee{ID: 404, Name: "Ghost", Surname: "Ghost"})

	if !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("got %v, want models.ErrNotFound", err)
	}
}

func TestServiceRepositoryUpdateKeepsTheCompany(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	companyID, err := NewCompanyRepository(db).Create(ctx, models.Company{Name: "Romashka", Timezone: "UTC"})
	if err != nil {
		t.Fatalf("create company: %v", err)
	}

	repo := NewServiceRepository(db)
	id, err := repo.Create(ctx, models.Service{CompanyID: int(companyID), Name: "Haircut", Duration: 30, Price: 1000})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	err = repo.UpdateService(ctx, models.Service{ID: int(id), CompanyID: 999, Name: "Long haircut", Duration: 60, Price: 1500})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	got, err := repo.GetServiceById(ctx, int(id))
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "Long haircut" || got.Duration != 60 || got.Price != 1500 {
		t.Errorf("got %+v", got)
	}
	if got.CompanyID != int(companyID) {
		t.Errorf("company changed to %d, an update must not move the service", got.CompanyID)
	}
}

func TestServiceRepositoryUpdateMissingService(t *testing.T) {
	repo := NewServiceRepository(newTestDB(t))

	err := repo.UpdateService(context.Background(), models.Service{ID: 404, Name: "Ghost", Duration: 10})

	if !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("got %v, want models.ErrNotFound", err)
	}
}

func TestClientRepositoryUpdateKeepsTheCompany(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	companyID, err := NewCompanyRepository(db).Create(ctx, models.Company{Name: "Romashka", Timezone: "UTC"})
	if err != nil {
		t.Fatalf("create company: %v", err)
	}

	repo := NewClientRepository(db)
	id, err := repo.Create(ctx, models.Client{CompanyID: int(companyID), Name: "Ivan", Phone: "79990000000"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	err = repo.UpdateClient(ctx, models.Client{
		ID: int(id), CompanyID: 999, Name: "Ivan Petrov", Phone: "79991112233", Email: "ivan@example.com", Comment: "regular",
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	got, err := repo.GetClientById(ctx, int(id))
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "Ivan Petrov" || got.Phone != "79991112233" || got.Email != "ivan@example.com" || got.Comment != "regular" {
		t.Errorf("got %+v", got)
	}
	if got.CompanyID != int(companyID) {
		t.Errorf("company changed to %d, an update must not move the client", got.CompanyID)
	}
}

func TestClientRepositoryUpdateRejectsADuplicatePhone(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	companyID, err := NewCompanyRepository(db).Create(ctx, models.Company{Name: "Romashka", Timezone: "UTC"})
	if err != nil {
		t.Fatalf("create company: %v", err)
	}

	repo := NewClientRepository(db)
	if _, err := repo.Create(ctx, models.Client{CompanyID: int(companyID), Name: "Anna", Phone: "79990000001"}); err != nil {
		t.Fatalf("create first: %v", err)
	}
	second, err := repo.Create(ctx, models.Client{CompanyID: int(companyID), Name: "Ivan", Phone: "79990000002"})
	if err != nil {
		t.Fatalf("create second: %v", err)
	}

	err = repo.UpdateClient(ctx, models.Client{ID: int(second), Name: "Ivan", Phone: "79990000001"})

	if err == nil {
		t.Fatal("expected the unique phone constraint to reject the update")
	}
}

func TestClientRepositoryUpdateMissingClient(t *testing.T) {
	repo := NewClientRepository(newTestDB(t))

	err := repo.UpdateClient(context.Background(), models.Client{ID: 404, Name: "Ghost", Phone: "79990000000"})

	if !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("got %v, want models.ErrNotFound", err)
	}
}
