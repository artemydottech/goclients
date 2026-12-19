package app

import (
	"database/sql"
	"net/http"

	"github.com/artemydottech/goclients/internal/handlers"
	"github.com/artemydottech/goclients/internal/repository"
	"github.com/artemydottech/goclients/internal/service"
)

type Options struct {
	DebugEndpoints bool
	PublicOnly     bool
}

func New(db *sql.DB, opts Options) http.Handler {
	userRepo := repository.NewUserRepository(db)
	userServ := service.NewUserService(userRepo)
	userHandlers := handlers.NewUserHandler(userServ)

	companiesRepo := repository.NewCompanyRepository(db)
	policyService := service.NewBookingPolicyService(repository.NewBookingPolicyRepository(db), companiesRepo)
	policyHandler := handlers.NewBookingPolicyHandler(policyService)
	companiesServ := service.NewCompanyService(companiesRepo)
	companiesHandlers := handlers.NewCompanyHandler(companiesServ)

	employeesRepo := repository.NewEmployeeRepository(db)
	employeesServ := service.NewEmployeeService(employeesRepo)
	employeesHandlers := handlers.NewEmployeeHandler(employeesServ)

	servicesRepo := repository.NewServiceRepository(db)
	catalogServ := service.NewCatalogService(servicesRepo)
	servicesHandlers := handlers.NewServiceHandler(catalogServ)

	assignmentsRepo := repository.NewAssignmentRepository(db)
	assignmentsServ := service.NewAssignmentService(assignmentsRepo, employeesRepo, servicesRepo)
	assignmentsHandlers := handlers.NewAssignmentHandler(assignmentsServ)

	clientsRepo := repository.NewClientRepository(db)
	clientMerge := handlers.NewClientMergeHandler(service.NewClientMergeService(clientsRepo, clientsRepo))
	clientsServ := service.NewClientService(clientsRepo)
	clientsHandlers := handlers.NewClientHandler(clientsServ)
	clientSearch := handlers.NewClientSearchHandler(service.NewClientSearchService(clientsRepo))
	clientTags := handlers.NewClientTagHandler(service.NewClientTagService(clientsRepo, clientsRepo))

	timeOffRepo := repository.NewTimeOffRepository(db)

	schedulesRepo := repository.NewScheduleRepository(db)
	schedulesServ := service.NewScheduleService(schedulesRepo, employeesRepo)

	appointmentsRepo := repository.NewAppointmentRepository(db)
	reminderState := handlers.NewReminderStateHandler(service.NewReminderStateService(appointmentsRepo))
	payments := handlers.NewPaymentHandler(service.NewPaymentService(appointmentsRepo))
	appointmentsServ := service.NewAppointmentService(
		appointmentsRepo, clientsRepo, employeesRepo, servicesRepo, assignmentsRepo, schedulesServ, companiesRepo, timeOffRepo, policyService,
	)
	appointmentsHandlers := handlers.NewAppointmentHandler(appointmentsServ)
	appointmentHistory := handlers.NewAppointmentHistoryHandler(service.NewAppointmentHistoryService(appointmentsRepo, appointmentsRepo))
	bookingService := service.NewIdempotentBookingService(appointmentsServ, appointmentsRepo)
	idempotentBooking := handlers.NewIdempotentBookingHandler(bookingService)
	appointmentComment := handlers.NewAppointmentCommentHandler(service.NewAppointmentCommentService(appointmentsRepo))
	appointmentSearch := handlers.NewAppointmentSearchHandler(service.NewAppointmentSearchService(appointmentsRepo))
	companyReport := handlers.NewCompanyReportHandler(service.NewCompanyReportService(appointmentsRepo, companiesRepo))
	slotsServ := service.NewSlotsService(
		schedulesServ, appointmentsRepo, employeesRepo, servicesRepo, assignmentsRepo, companiesRepo, timeOffRepo, policyService,
	)
	schedulesHandlers := handlers.NewScheduleHandler(schedulesServ, slotsServ)
	availability := handlers.NewAvailabilityHandler(service.NewAvailabilityService(servicesRepo, assignmentsRepo, slotsServ))

	timeOffServ := service.NewTimeOffService(timeOffRepo, employeesRepo, appointmentsRepo)
	timeOffHandlers := handlers.NewTimeOffHandler(timeOffServ)

	healthHandlers := handlers.NewHealthHandler(db)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", healthHandlers.Live)
	mux.HandleFunc("GET /readyz", healthHandlers.Ready)

	mux.HandleFunc("POST /bookings", handlers.PublicBooking(service.NewPublicBookingService(clientsRepo, bookingService)))
	mux.HandleFunc("GET /slots", schedulesHandlers.GetFreeSlots)

	if opts.PublicOnly {
		return mux
	}

	mux.HandleFunc("POST /users", userHandlers.CreateUser)
	mux.HandleFunc("GET /users", userHandlers.GetAllUsers)
	mux.HandleFunc("GET /users/{id}", userHandlers.GetUserById)
	mux.HandleFunc("DELETE /users/{id}", userHandlers.DeleteUser)

	mux.HandleFunc("POST /companies", companiesHandlers.CreateCompany)
	mux.HandleFunc("GET /companies", companiesHandlers.GetAllCompanies)
	mux.HandleFunc("GET /companies/{id}", companiesHandlers.GetCompanyById)
	mux.HandleFunc("GET /companies/{id}/booking-policy", policyHandler.Get)
	mux.HandleFunc("PUT /companies/{id}/booking-policy", policyHandler.Put)
	mux.HandleFunc("GET /companies/{id}/report", companyReport.Get)
	mux.HandleFunc("GET /companies/{id}/report/export", companyReport.Export)
	mux.HandleFunc("PUT /companies/{id}", companiesHandlers.UpdateCompany)
	mux.HandleFunc("DELETE /companies/{id}", companiesHandlers.DeleteCompany)

	mux.HandleFunc("POST /employees", employeesHandlers.CreateEmployee)
	mux.HandleFunc("GET /employees", employeesHandlers.GetAllEmployees)
	mux.HandleFunc("GET /employees/{id}", employeesHandlers.GetEmployeeById)
	mux.HandleFunc("PUT /employees/{id}", employeesHandlers.UpdateEmployee)
	mux.HandleFunc("DELETE /employees/{id}", employeesHandlers.DeleteEmployee)

	mux.HandleFunc("POST /services", servicesHandlers.CreateService)
	mux.HandleFunc("GET /services", servicesHandlers.GetAllServices)
	mux.HandleFunc("GET /services/{id}", servicesHandlers.GetServiceById)
	mux.HandleFunc("PUT /services/{id}", servicesHandlers.UpdateService)
	mux.HandleFunc("DELETE /services/{id}", servicesHandlers.DeleteService)

	mux.HandleFunc("PUT /employees/{id}/services", assignmentsHandlers.SetEmployeeServices)
	mux.HandleFunc("GET /employees/{id}/services", assignmentsHandlers.GetEmployeeServices)
	mux.HandleFunc("GET /services/{id}/employees", assignmentsHandlers.GetServiceEmployees)

	mux.HandleFunc("POST /clients", clientsHandlers.CreateClient)
	mux.HandleFunc("GET /clients", clientsHandlers.GetAllClients)
	mux.HandleFunc("GET /clients/search", clientSearch.Search)
	mux.HandleFunc("GET /clients/export", clientSearch.Export)
	mux.HandleFunc("GET /clients/{id}", clientsHandlers.GetClientById)
	mux.HandleFunc("POST /clients/{id}/merge-preview", clientMerge.Preview)
	mux.HandleFunc("POST /clients/{id}/merge", clientMerge.Merge)
	mux.HandleFunc("GET /clients/{id}/merges", clientMerge.History)
	mux.HandleFunc("GET /clients/{id}/tags", clientTags.Get)
	mux.HandleFunc("PUT /clients/{id}/tags", clientTags.Replace)
	mux.HandleFunc("PUT /clients/{id}", clientsHandlers.UpdateClient)
	mux.HandleFunc("DELETE /clients/{id}", clientsHandlers.DeleteClient)
	mux.HandleFunc("GET /clients/{id}/stats", appointmentsHandlers.GetClientStats)

	mux.HandleFunc("POST /appointments", idempotentBooking.Create)
	mux.HandleFunc("GET /appointments", appointmentsHandlers.GetAllAppointments)
	mux.HandleFunc("GET /appointments/search", appointmentSearch.Search)
	mux.HandleFunc("GET /appointments/export", appointmentSearch.Export)
	mux.HandleFunc("GET /appointments/{id}", appointmentsHandlers.GetAppointmentById)
	mux.HandleFunc("GET /appointments/{id}/reminder", reminderState.State)
	mux.HandleFunc("GET /appointments/{id}/reminder/attempts", reminderState.Attempts)
	mux.HandleFunc("POST /appointments/{id}/reminder/retry", reminderState.Retry)
	mux.HandleFunc("GET /appointments/{id}/payments", payments.Ledger)
	mux.HandleFunc("POST /appointments/{id}/payments", payments.Pay)
	mux.HandleFunc("POST /payments/{id}/refund", payments.Refund)
	mux.HandleFunc("GET /payments/{id}", payments.Get)
	mux.HandleFunc("GET /appointments/{id}/history", appointmentHistory.List)
	mux.HandleFunc("PUT /appointments/{id}/status", appointmentsHandlers.SetStatus)
	mux.HandleFunc("PUT /appointments/{id}/comment", appointmentComment.Update)
	mux.HandleFunc("PUT /appointments/{id}/time", appointmentsHandlers.Reschedule)
	mux.HandleFunc("DELETE /appointments/{id}", appointmentsHandlers.DeleteAppointment)

	mux.HandleFunc("PUT /employees/{id}/schedule", schedulesHandlers.SetEmployeeSchedule)
	mux.HandleFunc("GET /employees/{id}/schedule", schedulesHandlers.GetEmployeeSchedule)
	mux.HandleFunc("GET /services/{id}/availability", availability.Search)

	mux.HandleFunc("POST /employees/{id}/time-off", timeOffHandlers.CreateTimeOff)
	mux.HandleFunc("GET /employees/{id}/time-off", timeOffHandlers.GetTimeOff)
	mux.HandleFunc("DELETE /time-off/{id}", timeOffHandlers.DeleteTimeOff)

	if opts.DebugEndpoints {
		mountDebug(mux)
	}

	return mux
}
